package auth

import (
	"net/http"
	"time"

	identityv1 "github.com/callmhejerry/go-sms/gen/go_sms/identity/v1"
	authdto "github.com/callmhejerry/go-sms/internal/gateway/services/auth/auth_dto"
)

func (a *AuthHandler) SetCookie(w http.ResponseWriter, sessionToken string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     a.cookieName,
		Value:    sessionToken,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
		Secure:   a.secure,
		HttpOnly: true,
	})
}

func toUserDto(user *identityv1.User) authdto.UserResponse {
	return authdto.UserResponse{
		ID:        user.Id,
		Email:     user.Email,
		Verified:  user.EmailVerified,
		CreatedAt: user.CreatedAt.AsTime().Format(time.RFC3339),
	}
}

func toSessionDto(session *identityv1.Session) authdto.SessionResponse {
	return authdto.SessionResponse{
		Token:     session.SessionToken,
		User:      toUserDto(session.User),
		ExpiresAt: session.ExpiresAt.AsTime().Format(time.RFC3339),
	}
}
