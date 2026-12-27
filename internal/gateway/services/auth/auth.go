package auth

import (
	"context"
	"net/http"
	"time"

	identityv1 "github.com/callmhejerry/go-sms/gen/go_sms/identity/v1"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	"github.com/callmhejerry/go-sms/internal/gateway/middleware"
	authdto "github.com/callmhejerry/go-sms/internal/gateway/services/auth/auth_dto"
	"github.com/callmhejerry/go-sms/internal/platform/httpx"
)

type AuthHandler struct {
	authClient identityv1connect.AuthServiceClient
	secure     bool
	cookieName string
}

func NewAuthHandler(
	authClient identityv1connect.AuthServiceClient,
	secure bool,
	cookieName string,
) *AuthHandler {
	return &AuthHandler{authClient: authClient, secure: secure, cookieName: cookieName}
}

func (a *AuthHandler) Mount(api *http.ServeMux, identify middleware.Middleware) {
	authv1 := http.NewServeMux()
	protected := http.NewServeMux()
	api.Handle("/v1/auth/", http.StripPrefix("/v1/auth", authv1))

	authv1.Handle("/", identify(protected))

	authv1.HandleFunc("POST /web/signup", a.webSignUp)
	authv1.HandleFunc("POST /web/login", a.webLogin)
	authv1.HandleFunc("POST /signup", a.signUp)
	authv1.HandleFunc("POST /login", a.login)
	authv1.HandleFunc("POST /password/reset/request", a.requestPasswordReset)
	authv1.HandleFunc("POST /password/reset", a.resetPassword)

	protected.HandleFunc("GET /logout", a.logout)
	protected.HandleFunc("POST /verify-email", a.verifyEmail)
	protected.HandleFunc("POST /request-email-verification", a.requestEmailVerification)
}

func (a *AuthHandler) webSignUp(w http.ResponseWriter, r *http.Request) {
	var signUpRequest authdto.SignupRequest

	if err := httpx.DecodeRequestBody(w, r, &signUpRequest); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	response, err := a.authClient.SignUp(r.Context(), &identityv1.SignUpRequest{
		Email:    signUpRequest.Email,
		Password: signUpRequest.Password,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}

	session := response.Session
	a.SetCookie(w, session.SessionToken, int(time.Until(session.ExpiresAt.AsTime()).Round(time.Second).Seconds()))
	httpx.Respond(w, http.StatusOK, toUserDto(response.Session.User))
}

func (a *AuthHandler) webLogin(w http.ResponseWriter, r *http.Request) {
	var loginRequest authdto.LoginRequest
	if err := httpx.DecodeRequestBody(w, r, &loginRequest); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	response, err := a.authClient.Login(r.Context(), &identityv1.LoginRequest{
		Email:    loginRequest.Email,
		Password: loginRequest.Password,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	session := response.Session
	a.SetCookie(w, session.SessionToken, int(time.Until(session.ExpiresAt.AsTime()).Round(time.Second).Seconds()))
	httpx.Respond(w, http.StatusOK, toUserDto(session.User))
}

func (a *AuthHandler) signUp(w http.ResponseWriter, r *http.Request) {
	var signUpRequest authdto.SignupRequest

	if err := httpx.DecodeRequestBody(w, r, &signUpRequest); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	response, err := a.authClient.SignUp(r.Context(), &identityv1.SignUpRequest{
		Email:    signUpRequest.Email,
		Password: signUpRequest.Password,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}

	httpx.Respond(w, http.StatusOK, toSessionDto(response.Session))
}

func (a *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	var loginRequest authdto.LoginRequest
	if err := httpx.DecodeRequestBody(w, r, &loginRequest); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	session, err := a.authClient.Login(r.Context(), &identityv1.LoginRequest{
		Email:    loginRequest.Email,
		Password: loginRequest.Password,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, toSessionDto(session.Session))
}

func (a *AuthHandler) requestEmailVerification(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Email string `json:"email"`
	}
	if err := httpx.DecodeRequestBody(w, r, &request); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	response, err := a.authClient.EmailVerification(r.Context(), &identityv1.EmailVerificationRequest{
		Email: request.Email,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]string{
		"message": response.Message,
	})
}

func (a *AuthHandler) LookupSession(
	ctx context.Context,
	sessionToken string,
) (*authdto.SessionResponse, error) {
	response, err := a.authClient.LookupSession(ctx, &identityv1.LookupSessionRequest{
		SessionToken: sessionToken,
	})
	if err != nil {
		return nil, err
	}
	session := toSessionDto(response.Session)
	return &session, nil
}

func (a *AuthHandler) verifyEmail(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request struct {
		Token string `json:"token"`
	}
	user := middleware.UserFromCtx(r.Context())

	if err := httpx.DecodeRequestBody(w, r, &request); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	response, err := a.authClient.VerifyEmail(r.Context(), &identityv1.VerifyEmailRequest{
		UserId: user.ID.String(),
		Token:  request.Token,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, toUserDto(response.User))
}

func (a *AuthHandler) requestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Email string `json:"email"`
	}
	if err := httpx.DecodeRequestBody(w, r, &request); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	response, err := a.authClient.PasswordReset(r.Context(), &identityv1.PasswordResetRequest{
		Email: request.Email,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, map[string]string{
		"message": response.Message,
	})
}

func (a *AuthHandler) resetPassword(w http.ResponseWriter, r *http.Request) {
	var request authdto.ResetPasswordRequest
	if err := httpx.DecodeRequestBody(w, r, &request); err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	response, err := a.authClient.ResetPassword(r.Context(), &identityv1.ResetPasswordRequest{
		Email:       request.Email,
		Token:       request.Token,
		NewPassword: request.NewPassword,
	})
	if err != nil {
		httpx.RespondWithError(w, r, err)
		return
	}
	httpx.Respond(w, http.StatusOK, response)
}

func (a *AuthHandler) logout(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromCtx(r.Context())
	if user != nil {
		a.authClient.Logout(r.Context(), &identityv1.LogoutRequest{SessionToken: user.SessionToken})
		a.SetCookie(w, "", -1)
	}
}
