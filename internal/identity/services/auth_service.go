package identity_service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"log/slog"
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
	sessionTTL                        = 7 * 24 * time.Hour
	emailVerificationTokenTTL         = 10 * time.Minute
	resetPasswordVerificationTokenTTL = 10 * time.Minute
)

var (
	INVALID_EMAIL_OR_PASSWORD_ERR = app_error.NewAppError(
		app_error.UnauthorizedCode,
		"INVALID_EMAIL_OR_PASSWORD", "identity", "invalid email or password", nil)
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
	logger         *slog.Logger
}

func NewAuthService(
	authRepo identity_repository.AuthRepository,
	passwordHasher *Hasher,
	now func() time.Time,
	mailer mailer.MailerInterface,
	logger *slog.Logger,
) *AuthService {
	return &AuthService{
		authRepository: authRepo,
		passwordHasher: passwordHasher,
		now:            now,
		mailer:         mailer,
		logger:         logger,
	}
}

func (s *AuthService) SignUp(
	ctx context.Context,
	email, password string,
) (*identity_domain.SessionEntity, error) {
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

	if err != nil {
		return nil, err
	}
	s.sendEmailVerificationToken(ctx, *user,
		emailVerification,
		"Confirm Email",
		mailtemplates.VerificationEmailData{
			AppName:   "go-sms",
			ExpiresIn: emailVerificationTokenTTL.Round(time.Second).String(),
			Purpose:   "confirm your email",
		},
	)
	return s.StartSession(ctx, *user, sessionTTL)
}

func (s *AuthService) Login(
	ctx context.Context,
	email, password string,
) (*identity_domain.SessionEntity, error) {
	user, err := s.authRepository.GetUserByEmail(ctx, email)
	if err != nil {
		if appErr, ok := errors.AsType[*app_error.AppError](err); ok {
			if appErr.Code != app_error.InternalCode {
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

	return s.StartSession(ctx, *user, sessionTTL)
}

func (s *AuthService) StartSession(
	ctx context.Context,
	user identity_domain.UserEntity,
	ttl time.Duration,
) (*identity_domain.SessionEntity, error) {
	token := rand.Text()
	tokenHash := sha256.Sum256([]byte(token))

	expiresAt := s.now().Add(ttl)
	err := s.authRepository.CreateSession(ctx, tokenHash[:], user.ID, expiresAt)
	if err != nil {
		return nil, err
	}
	return &identity_domain.SessionEntity{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
	}, nil
}

func (s *AuthService) RequestEmailVerification(
	ctx context.Context,
	email string,
) error {
	invalidFields := make(map[string]string)

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address == "" {
		invalidFields["email"] = "invalid email address"
	}
	if len(invalidFields) > 0 {
		return app_error.ValidationError(invalidFields)
	}

	user, err := s.authRepository.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}
	s.sendEmailVerificationToken(ctx, *user,
		emailVerification,
		"Confirm Email",
		mailtemplates.VerificationEmailData{
			AppName:   "go-sms",
			ExpiresIn: emailVerificationTokenTTL.Round(time.Second).String(),
			Purpose:   "confirm your email",
		},
	)
	return nil
}

func (s *AuthService) VerifyEmail(
	ctx context.Context,
	userID uuid.UUID,
	token string,
) (*identity_domain.UserEntity, error) {
	tokenHash := sha256.Sum256([]byte(token))
	err := s.authRepository.UseToken(ctx, userID, tokenHash[:], string(emailVerification))
	if err != nil {
		return nil, err
	}
	user, err := s.authRepository.MarkUserAsVerified(ctx, userID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) LookupSession(
	ctx context.Context,
	sessionToken string,
) (*identity_domain.SessionEntity, error) {
	session, err := s.authRepository.GetSession(ctx, sessionToken)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (s *AuthService) RequestPasswordReset(
	ctx context.Context,
	email string,
) error {
	user, err := s.authRepository.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}
	s.sendEmailVerificationToken(
		ctx, *user,
		resetPassword,
		"Reset Password",
		mailtemplates.VerificationEmailData{
			AppName:   "go-sms",
			ExpiresIn: resetPasswordVerificationTokenTTL.Round(time.Second).String(),
			Purpose:   "reset your password",
		},
	)

	return nil
}

func (s *AuthService) ResetPassword(
	ctx context.Context,
	token string,
	email string,
	newPassword string,
) error {
	user, err := s.authRepository.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}

	invalidFields := make(map[string]string)
	if !s.passwordHasher.ValidPassword(newPassword) {
		invalidFields["password"] = "Password must be atleast 8 characters long and must contain atleast one lowercase , uppercase and special character"
	}
	if len(invalidFields) > 0 {
		return app_error.ValidationError(invalidFields)
	}

	tokenHash := sha256.Sum256([]byte(token))
	err = s.authRepository.UseToken(ctx, user.ID, tokenHash[:], string(resetPassword))
	if err != nil {
		return err
	}

	passwordHash, err := s.passwordHasher.HashPassword(ctx, newPassword)
	if err != nil {
		return err
	}

	return s.authRepository.UpdatePassword(ctx, user.ID, passwordHash)
}

func (s *AuthService) Logout(
	ctx context.Context,
	tokenHash string,
) error {
	return s.authRepository.Logout(ctx, tokenHash)
}

func (s *AuthService) sendEmailVerificationToken(
	ctx context.Context,
	user identity_domain.UserEntity,
	purpose emailVerificationPurpose,
	subject string,
	data mailtemplates.VerificationEmailData,
) error {
	expiresAt := s.now().Add(emailVerificationTokenTTL)
	token := rand.Text()[:6]
	tokenHash := sha256.Sum256([]byte(token))
	err := s.authRepository.CreateEmailVerificationToken(ctx, tokenHash[:], user.ID, string(purpose), expiresAt)
	if err != nil {
		return err
	}

	data.Code = token

	err = s.mailer.Send(ctx, user.Email, subject, mailtemplates.VerificationTmpl, data)
	if err != nil && s.logger != nil {
		s.logger.Warn("Failed to send verification mail", "err", err.Error())
	}
	return nil
}
