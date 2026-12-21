package identity_service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"uuid"

	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_repository "github.com/callmhejerry/go-sms/internal/identity/repository"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
	"github.com/callmhejerry/go-sms/internal/platform/mailer"
	mailtemplates "github.com/callmhejerry/go-sms/internal/platform/mailer/mail_templates"
)

const (
	sessionTTL                = 7 * 24 * time.Hour
	emailVerificationTokenTTL = 10 * time.Minute
)

var (
	INVALID_EMAIL_OR_PASSWORD_ERR = app_error.NewAppError("INVALID_EMAIL_OR_PASSWORD", "invalid email or password", http.StatusUnauthorized, nil)
)

type emailVerificationPurpose string

const (
	emailVerification emailVerificationPurpose = "email_verification"
	resetPassword     emailVerificationPurpose = "reset_password"
)

type AuthService struct {
	authRepository identity_repository.AuthRepository
	passwordHasher *Hasher
	now            func() time.Time
	mailer         mailer.MailerInterface
}

func NewAuthService(
	authRepo identity_repository.AuthRepository,
	passwordHasher *Hasher,
	now func() time.Time,
	mailer mailer.MailerInterface,
) *AuthService {
	return &AuthService{
		authRepository: authRepo,
		passwordHasher: passwordHasher,
		now:            now,
		mailer:         mailer,
	}
}

func (s *AuthService) SignUp(
	ctx context.Context,
	email, password string,
) (*identity_domain.UserEntity, error) {
	invalidFields := make(map[string]string)

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address == "" {
		invalidFields["email"] = "invalid email address"
	}
	if !s.passwordHasher.ValidPassword(password) {
		invalidFields["password"] = "Password must be atleast 8 characters long and must contain atleast one lowercase , uppercase and special character"
	}

	if len(invalidFields) > 0 {
		return nil, app_error.ValidationError(invalidFields)
	}

	passwordHash, err := s.passwordHasher.HashPassword(ctx, password)
	if err != nil {
		return nil, err
	}
	user, err := s.authRepository.CreateUser(ctx, strings.ToLower(email), passwordHash, identity_domain.Applicant)
	s.sendEmailVerificationToken(ctx, *user)
	return user, err
}

func (s *AuthService) Login(
	ctx context.Context,
	email, password string,
) (*identity_domain.SessionEntity, error) {
	user, err := s.authRepository.GetUserByEmail(ctx, email)
	if err != nil {
		if appErr, ok := errors.AsType[*app_error.AppError](err); ok {
			if appErr.Code != app_error.INTERNAL_CODE {
				return nil, INVALID_EMAIL_OR_PASSWORD_ERR
			}
		}
		return nil, err
	}

	match, err := s.passwordHasher.CheckPassword(password, user.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, INVALID_EMAIL_OR_PASSWORD_ERR
	}

	return s.StartSession(ctx, *user)
}

func (s *AuthService) StartSession(
	ctx context.Context,
	user identity_domain.UserEntity,
) (*identity_domain.SessionEntity, error) {
	token := rand.Text()
	tokenHash := sha256.Sum256([]byte(token))

	expiresAt := s.now().Add(sessionTTL)
	err := s.authRepository.CreateSession(ctx, tokenHash[:], user.ID, expiresAt)
	if err != nil {
		return nil, err
	}
	return &identity_domain.SessionEntity{
		Token:     token,
		UserId:    user.ID,
		ExpiresAt: expiresAt,
		UserEmail: user.Email,
		Verified:  user.VerifiedAt != nil,
	}, nil
}

func (s *AuthService) RequestEmailVerification(
	ctx context.Context,
	email string,
) error {
	user, err := s.authRepository.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}
	return s.sendEmailVerificationToken(ctx, *user)
}

func (s *AuthService) VerifyEmail(
	ctx context.Context,
	userID uuid.UUID,
	token string,
) *app_error.AppError {
	tokenHash := sha256.Sum256([]byte(token))
	err := s.authRepository.UseToken(ctx, userID, tokenHash[:], string(emailVerification))
	if err != nil {
		return err
	}
	_, err = s.authRepository.MarkUserAsVerified(ctx, userID)
	return err
}

func (s *AuthService) sendEmailVerificationToken(
	ctx context.Context,
	user identity_domain.UserEntity,
) error {
	expiresAt := s.now().Add(emailVerificationTokenTTL)
	token := rand.Text()[:6]
	tokenHash := sha256.Sum256([]byte(token))
	err := s.authRepository.CreateEmailVerificationToken(ctx, tokenHash[:], user.ID, string(emailVerification), expiresAt)
	if err != nil {
		return err
	}
	verificationData := mailtemplates.VerificationEmailData{
		AppName:   "go-sms",
		Code:      token,
		ExpiresIn: emailVerificationTokenTTL.String(),
	}

	return s.mailer.Send(ctx, user.Email, "Verification mail", mailtemplates.VerificationTmpl, verificationData)
}
