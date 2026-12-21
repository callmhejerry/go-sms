package identity_repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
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
	EMAIL_ALREADY_EXIST_CODE        = "EMAIL_ALREADY_EXIST"
	INVALID_TOKEN_CODE              = "INVALID_TOKEN"
	INVALID_OR_EXPIRED_SESSION_CODE = "INVALID_OR_EXPIRED_SESSION"
)

type AuthRepository interface {
	CreateUser(
		ctx context.Context,
		email, passwordHash string, userType identity_domain.UserType,
	) (*identity_domain.UserEntity, *app_error.AppError)

	CreateSession(
		ctx context.Context,
		tokenHash []byte,
		userID uuid.UUID,
		expiresAt time.Time,
	) *app_error.AppError

	CreateEmailVerificationToken(
		ctx context.Context,
		tokenHash []byte,
		userID uuid.UUID,
		purpose string,
		expiresAt time.Time,
	) *app_error.AppError

	GetUserByEmail(
		ctx context.Context,
		email string,
	) (*identity_domain.UserEntity, *app_error.AppError)

	UseToken(
		ctx context.Context,
		userID uuid.UUID,
		tokenHash []byte,
		purpose string,
	) *app_error.AppError

	MarkUserAsVerified(
		ctx context.Context, userId uuid.UUID,
	) (*identity_domain.UserEntity, *app_error.AppError)

	GetSession(
		ctx context.Context,
		token string,
	) (*identity_domain.SessionEntity, *app_error.AppError)
}

type AuthPostgresRepository struct {
	pool    *pgxpool.Pool
	queries *identity_db.Queries
}

func NewAuthRepository(pool *pgxpool.Pool) AuthRepository {
	return &AuthPostgresRepository{
		pool:    pool,
		queries: identity_db.New(pool),
	}
}

func (r *AuthPostgresRepository) CreateUser(
	ctx context.Context,
	email, passwordHash string,
	userType identity_domain.UserType,
) (*identity_domain.UserEntity, *app_error.AppError) {
	user, err := r.queries.CreateUser(ctx, identity_db.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
		Type:         string(userType),
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == postgres.UniqueViolation {
				return nil, app_error.NewAppError(EMAIL_ALREADY_EXIST_CODE, "A user with this email already exist", http.StatusConflict, err)
			}
		}
		return nil, app_error.Internal(err)
	}
	return identity_domain.UserFromDb(user), nil
}

func (r *AuthPostgresRepository) CreateSession(
	ctx context.Context,
	tokenHash []byte,
	userID uuid.UUID,
	expiresAt time.Time,
) *app_error.AppError {
	_, err := r.queries.CreateSession(ctx, identity_db.CreateSessionParams{
		TokenHash: tokenHash,
		UserID:    userID,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == postgres.ForiegnKeyViolation {
				return app_error.NotFound(err, "user not found")
			}
		}
		return app_error.Internal(err)
	}
	return nil
}

func (r *AuthPostgresRepository) CreateEmailVerificationToken(
	ctx context.Context,
	tokenHash []byte,
	userID uuid.UUID,
	purpose string,
	expiresAt time.Time,
) *app_error.AppError {
	if err := r.queries.CreateEmailVerification(ctx, identity_db.CreateEmailVerificationParams{
		TokenHash: tokenHash,
		UserID:    userID,
		Purpose:   purpose,
		ExpiresAt: expiresAt,
	}); err != nil {
		return app_error.Internal(err)
	}
	return nil
}

func (r *AuthPostgresRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (*identity_domain.UserEntity, *app_error.AppError) {
	user, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, app_error.NotFound(err, "user not found")
		}
		return nil, app_error.Internal(err)
	}
	return identity_domain.UserFromDb(user), nil
}

func (r *AuthPostgresRepository) UseToken(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash []byte,
	purpose string,
) *app_error.AppError {
	_, err := r.queries.UseEmailToken(ctx, identity_db.UseEmailTokenParams{
		TokenHash: tokenHash,
		UserID:    userID,
		Purpose:   purpose,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return app_error.NewAppError(
				INVALID_TOKEN_CODE,
				"invalid token", http.StatusBadRequest, err,
			)
		}
		return app_error.Internal(err)
	}
	return nil
}

func (r *AuthPostgresRepository) MarkUserAsVerified(
	ctx context.Context, userId uuid.UUID,
) (*identity_domain.UserEntity, *app_error.AppError) {
	user, err := r.queries.MarkUserAsVerified(ctx, userId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, app_error.NotFound(err, "user not found")
		}
		return nil, app_error.Internal(err)
	}
	return identity_domain.UserFromDb(user), nil
}

func (r *AuthPostgresRepository) GetSession(
	ctx context.Context,
	token string,
) (*identity_domain.SessionEntity, *app_error.AppError) {
	tokenHash := sha256.Sum256([]byte(token))
	session, err := r.queries.GetSession(ctx, tokenHash[:])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, app_error.NewAppError(INVALID_OR_EXPIRED_SESSION_CODE, "invalid or expired session, please login again", http.StatusBadRequest, err)
		}
		return nil, app_error.Internal(err)
	}
	return &identity_domain.SessionEntity{
		Token:     token,
		UserId:    session.UserID,
		UserEmail: session.Email,
		Verified:  session.VerifiedAt != nil,
		ExpiresAt: session.ExpiresAt,
	}, nil
}
