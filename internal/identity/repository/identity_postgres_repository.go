package identity_repository

import (
	"context"
	"uuid"

	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_db "github.com/callmhejerry/go-sms/internal/identity/postgres/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

type IdentityPostgresRepository struct {
	pool    *pgxpool.Pool
	queries *identity_db.Queries
}

func NewIdentityPostgresRepository(pool *pgxpool.Pool) IdentityRepository {
	return &IdentityPostgresRepository{
		pool:    pool,
		queries: identity_db.New(pool),
	}
}

func (r *IdentityPostgresRepository) CreateSchool(
	ctx context.Context,
	id uuid.UUID, legalName, displayName, slug string,
) (*identity_domain.SchoolEntity, error) {
	return nil, nil
}
func (r *IdentityPostgresRepository) CreateSchoolBranch(
	ctx context.Context,
	schoolId uuid.UUID,
	code, name, addressLine, city, state, lga string,
) (*identity_domain.SchoolBranchEntity, error) {
	return nil, nil
}
