package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"uuid"

	identityv1 "github.com/callmhejerry/go-sms/gen/go_sms/identity/v1"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
	"github.com/callmhejerry/go-sms/internal/platform/httpx"
)

var (
	ErrAmbigousToken = app_error.NewAppError(
		app_error.UnauthorizedCode,
		"AMGIGOUS_SESSION_TOKEN",
		"gateway",
		"please provide the session token in either the header or the cookie, not both",
		nil)
	ErrInvalidToken = app_error.NewAppError(
		app_error.UnauthorizedCode,
		"INVALID_SESSION_TOKEN",
		"gateway",
		"invalid session token", nil,
	)
	ErrSessionTokenNotFound = errors.New("session token not found")
)

type userKey struct{}

type User struct {
	ID           uuid.UUID
	SessionToken string
	Email        string
	Verified     bool
}

func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

func UserFromCtx(ctx context.Context) *User {
	if user, ok := ctx.Value(userKey{}).(User); ok {
		return &user
	}
	return nil
}

func Identify(
	authClient identityv1connect.AuthServiceClient,
	cookieName string,
) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sessionToken, err := extractSessionToken(r, cookieName)
			if err != nil {
				httpx.RespondWithError(w, r, err)
				return
			}
			response, err := authClient.LookupSession(r.Context(), &identityv1.LookupSessionRequest{
				SessionToken: sessionToken,
			})
			if err != nil {
				httpx.RespondWithError(w, r, err)
				return
			}
			session := response.Session
			parsedUserID, _ := uuid.Parse(session.User.Id)
			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), User{
				ID:       parsedUserID,
				Email:    session.User.Email,
				Verified: session.User.EmailVerified,
			})))
		})
	}
}

func extractSessionToken(r *http.Request, cookieName string) (string, error) {
	sessionFromCookie, err := getSessionTokenFromCookie(r, cookieName)
	sessionFromHeader, err := getSessionTokenFromHeader(r)

	if err != nil {
		return "", ErrInvalidToken
	}
	if sessionFromCookie != "" && sessionFromHeader != "" {
		return "", ErrAmbigousToken
	}
	if sessionFromCookie != "" {
		return sessionFromCookie, nil
	}
	return sessionFromHeader, nil
}

func getSessionTokenFromHeader(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	scheme, token, found := strings.Cut(authHeader, " ")
	if !found || scheme != "Bearer" || token == "" {
		return "", ErrSessionTokenNotFound
	}
	return token, nil
}

func getSessionTokenFromCookie(r *http.Request, cookieName string) (string, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil || cookie.Value == "" {
		return "", ErrSessionTokenNotFound
	}
	return cookie.Value, nil
}
