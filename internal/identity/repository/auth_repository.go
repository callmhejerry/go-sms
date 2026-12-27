package identity_repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"
	"uuid"

	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_db "github.com/callmhejerry/go-sms/internal/identity/postgres/db"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
	"github.com/callmhejerry/go-sms/internal/platform/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	USER_NOT_FOUND                  = "USER_NOT_FOUND"
	EMAIL_ALREADY_EXIST_CODE        = "EMAIL_ALREADY_EXIST"
	INVALID_TOKEN_CODE              = "INVALID_TOKEN"
	INVALID_OR_EXPIRED_SESSION_CODE = "INVALID_OR_EXPIRED_SESSION"
)

type AuthRepository interface {
	CreateUser(
		ctx context.Context,
		email, passwordHash string, userType identity_domain.UserType,
	) (*identity_domain.UserEntity, error)

	CreateSession(
		ctx context.Context,
		tokenHash []byte,
		userID uuid.UUID,
		expiresAt time.Time,
	) error

	CreateEmailVerificationToken(
		ctx context.Context,
		tokenHash []byte,
		userID uuid.UUID,
		purpose string,
		expiresAt time.Time,
	) error

	GetUserByEmail(
		ctx context.Context,
		email string,
	) (*identity_domain.UserEntity, error)

	UseToken(
		ctx context.Context,
		userID uuid.UUID,
		tokenHash []byte,
		purpose string,
	) error

	MarkUserAsVerified(
		ctx context.Context, userId uuid.UUID,
	) (*identity_domain.UserEntity, error)

	GetSession(
		ctx context.Context,
		token string,
	) (*identity_domain.SessionEntity, error)

	UpdatePassword(
		ctx context.Context,
		userId uuid.UUID,
		newPasswordHash string,
	) error

	Logout(
		ctx context.Context, tokenHash string,
	) error
}

type AuthPostgresRepository struct {
	pool    *pgxpool.Pool
	queries *identity_db.Queries
	service string
}

func NewAuthRepository(pool *pgxpool.Pool) AuthRepository {
	return &AuthPostgresRepository{
		pool:    pool,
		queries: identity_db.New(pool),
		service: "identity",
	}
}

func (r *AuthPostgresRepository) CreateUser(
	ctx context.Context,
	email, passwordHash string,
	userType identity_domain.UserType,
) (*identity_domain.UserEntity, error) {
	user, err := r.queries.CreateUser(ctx, identity_db.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
		Type:         string(userType),
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == postgres.UniqueViolation {
				return nil, app_error.NewAppError(
					app_error.ConflictCode,
					EMAIL_ALREADY_EXIST_CODE,
					r.service,
					"A user with this email already exist",
					err)
			}
		}
		return nil, app_error.Internal(err, r.service)
	}

	return identity_domain.UserFromDb(user), nil
}

func (r *AuthPostgresRepository) CreateSession(
	ctx context.Context,
	tokenHash []byte,
	userID uuid.UUID,
	expiresAt time.Time,
) error {
	_, err := r.queries.CreateSession(ctx, identity_db.CreateSessionParams{
		TokenHash: tokenHash,
		UserID:    userID,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == postgres.ForiegnKeyViolation {
				return app_error.NotFound(err, USER_NOT_FOUND, "user not found")
			}
		}
		return app_error.Internal(err, r.service)
	}
	return nil
}

func (r *AuthPostgresRepository) CreateEmailVerificationToken(
	ctx context.Context,
	tokenHash []byte,
	userID uuid.UUID,
	purpose string,
	expiresAt time.Time,
) error {
	if err := r.queries.CreateEmailVerification(ctx, identity_db.CreateEmailVerificationParams{
		TokenHash: tokenHash,
		UserID:    userID,
		Purpose:   purpose,
		ExpiresAt: expiresAt,
	}); err != nil {
		return app_error.Internal(err, r.service)
	}
	return nil
}

func (r *AuthPostgresRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (*identity_domain.UserEntity, error) {
	user, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, app_error.NotFound(err, USER_NOT_FOUND, "user not found")
		}
		return nil, app_error.Internal(err, r.service)
	}
	return identity_domain.UserFromDb(user), nil
}

func (r *AuthPostgresRepository) UseToken(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash []byte,
	purpose string,
) error {
	_, err := r.queries.UseEmailToken(ctx, identity_db.UseEmailTokenParams{
		TokenHash: tokenHash,
		UserID:    userID,
		Purpose:   purpose,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return app_error.NewAppError(
				app_error.InvalidCode,
				INVALID_TOKEN_CODE,
				r.service,
				"invalid token", err,
			)
		}
		return app_error.Internal(err, r.service)
	}
	return nil
}

func (r *AuthPostgresRepository) MarkUserAsVerified(
	ctx context.Context, userId uuid.UUID,
) (*identity_domain.UserEntity, error) {
	user, err := r.queries.MarkUserAsVerified(ctx, userId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, app_error.NotFound(err, USER_NOT_FOUND, "user not found")
		}
		return nil, app_error.Internal(err, r.service)
	}
	return identity_domain.UserFromDb(user), nil
}

func (r *AuthPostgresRepository) GetSession(
	ctx context.Context,
	token string,
) (*identity_domain.SessionEntity, error) {
	tokenHash := sha256.Sum256([]byte(token))
	session, err := r.queries.GetSession(ctx, tokenHash[:])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, app_error.NewAppError(
				app_error.InvalidCode,
				INVALID_OR_EXPIRED_SESSION_CODE,
				r.service,
				"invalid or expired session, please login again", err)
		}
		return nil, app_error.Internal(err, r.service)
	}
	return &identity_domain.SessionEntity{
		Token: token,
		User: identity_domain.UserEntity{
			ID:           session.UserID,
			Email:        session.Email,
			PasswordHash: "",
			Type:         identity_domain.UserType(session.Type),
			VerifiedAt:   session.VerifiedAt,
			CreatedAt:    session.CreatedAt,
		},
		ExpiresAt: session.ExpiresAt,
	}, nil
}

func (r *AuthPostgresRepository) UpdatePassword(
	ctx context.Context,
	userId uuid.UUID,
	newPasswordHash string,
) error {
	err := r.queries.UpdatePassword(ctx, identity_db.UpdatePasswordParams{
		ID:           userId,
		PasswordHash: newPasswordHash,
	})

	switch {
	case err == nil:
		return nil
	case errors.Is(err, pgx.ErrNoRows):
		return app_error.NewAppError(
			app_error.InvalidCode, USER_NOT_FOUND,
			r.service, "user not found",
			err)
	default:
		return app_error.Internal(err, r.service)
	}
}

func (r *AuthPostgresRepository) Logout(
	ctx context.Context, tokenHash string,
) error {
	err := r.queries.DeleteSession(ctx, []byte(tokenHash))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return app_error.Internal(err, r.service)
	}
	return nil
}
