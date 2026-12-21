package identity_repository

import (
	"context"
	"errors"
	"net/http"
	"uuid"

	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_db "github.com/callmhejerry/go-sms/internal/identity/postgres/db"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
	"github.com/callmhejerry/go-sms/internal/platform/postgres"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	SLUG_ALREADY_TAKEN_CODE = "SLUG_ALREADY_TAKEN"
)

type SchoolRequestRepository interface {
	CreateSchoolRequest(
		ctx context.Context,
		id uuid.UUID,
		legalName, displayName, slug string,
		status identity_domain.SchoolRequestStatus,
		userID uuid.UUID,
	) (*identity_domain.SchoolRequestEntity, error)
}

type SchoolRequestPostgresRepository struct {
	pool    *pgxpool.Pool
	queries *identity_db.Queries
}

func NewIdentityPostgresRepository(pool *pgxpool.Pool) SchoolRequestRepository {
	return &SchoolRequestPostgresRepository{
		pool:    pool,
		queries: identity_db.New(pool),
	}
}

func (r *SchoolRequestPostgresRepository) CreateSchoolRequest(
	ctx context.Context,
	id uuid.UUID, legalName, displayName, slug string,
	status identity_domain.SchoolRequestStatus,
	userId uuid.UUID,
) (*identity_domain.SchoolRequestEntity, error) {
	row, err := r.queries.CreateSchoolRequest(ctx, identity_db.CreateSchoolRequestParams{
		ID:          id,
		LegalName:   legalName,
		DisplayName: displayName,
		Slug:        slug,
		Status:      string(status),
		CreatedBy:   userId,
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == postgres.UniqueViolation {
				return nil, app_error.NewAppError(SLUG_ALREADY_TAKEN_CODE, "This slug has been taken", http.StatusConflict, err)
			}
		}
		return nil, app_error.Internal(err)
	}
	return identity_domain.SchoolRequestEntityFromDb(row), nil
}
