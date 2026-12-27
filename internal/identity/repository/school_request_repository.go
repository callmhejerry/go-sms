package identity_repository

import (
	"context"
	"errors"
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
	SLUG_ALREADY_TAKEN_CODE  = "SLUG_ALREADY_TAKEN"
	SCHOOL_REQUEST_NOT_FOUND = "SCHOOL_REQUEST_NOT_FOUND"
)

type SchoolRequestRepository interface {
	CreateSchoolRequest(
		ctx context.Context,
		legalName, displayName, slug string,
		status identity_domain.SchoolRequestStatus,
		userID uuid.UUID,
	) (*identity_domain.SchoolRequestEntity, error)

	SubmitSchoolRequestDocument(
		ctx context.Context,
		requestID uuid.UUID,
		schoolDocuments []identity_domain.SchoolRequestDocumentEntity,
	) error

	GetSchoolRequests(
		ctx context.Context,
		userID uuid.UUID,
	) ([]identity_domain.SchoolRequestEntity, error)
}

type SchoolRequestPostgresRepository struct {
	pool    *pgxpool.Pool
	queries *identity_db.Queries
	service string
}

func NewIdentityPostgresRepository(pool *pgxpool.Pool) SchoolRequestRepository {
	return &SchoolRequestPostgresRepository{
		pool:    pool,
		queries: identity_db.New(pool),
		service: "identity",
	}
}

func (r *SchoolRequestPostgresRepository) CreateSchoolRequest(
	ctx context.Context, legalName, displayName, slug string,
	status identity_domain.SchoolRequestStatus,
	userId uuid.UUID,
) (*identity_domain.SchoolRequestEntity, error) {
	row, err := r.queries.CreateSchoolRequest(ctx, identity_db.CreateSchoolRequestParams{
		LegalName:   legalName,
		DisplayName: displayName,
		Slug:        slug,
		Status:      string(status),
		CreatedBy:   userId,
	})
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == postgres.UniqueViolation {
				return nil, app_error.NewAppError(
					app_error.ConflictCode,
					SLUG_ALREADY_TAKEN_CODE,
					r.service,
					"This slug has been taken", err)
			}
		}
		return nil, app_error.Internal(err, r.service)
	}
	return identity_domain.SchoolRequestEntityFromDb(row), nil
}

func (r *SchoolRequestPostgresRepository) SubmitSchoolRequestDocument(
	ctx context.Context,
	requestID uuid.UUID,
	schoolDocuments []identity_domain.SchoolRequestDocumentEntity,
) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		for _, docs := range schoolDocuments {
			_, err := q.CreateSchoolRequestDocument(ctx, identity_db.CreateSchoolRequestDocumentParams{
				RequestID: requestID,
				Type:      string(docs.Type),
				Url:       docs.Url,
			})

			var pgErr *pgconn.PgError
			switch {
			case err == nil:
				continue
			case errors.As(err, &pgErr) && pgErr.Code == postgres.ForiegnKeyViolation:
				return app_error.NotFound(err, SCHOOL_REQUEST_NOT_FOUND, "no request with this id")
			default:
				return app_error.Internal(err, r.service)
			}
		}

		_, err := q.ChangeSchoolRequestStatus(ctx, identity_db.ChangeSchoolRequestStatusParams{
			ID:     requestID,
			Status: string(identity_domain.SUBMITTED),
		})
		if err != nil {
			return app_error.Internal(err, r.service)
		}

		return nil
	})
	return err
}

func (r *SchoolRequestPostgresRepository) GetSchoolRequests(
	ctx context.Context,
	userID uuid.UUID,
) ([]identity_domain.SchoolRequestEntity, error) {
	rows, err := r.queries.ListSchoolRequest(ctx, userID)

	if err != nil {
		return nil, app_error.Internal(err, r.service)
	}
	requests := make([]identity_domain.SchoolRequestEntity, 0, len(rows))
	for _, row := range rows {
		requests = append(requests, identity_domain.SchoolRequestEntity{
			ID:          row.ID,
			LegalName:   row.LegalName,
			Slug:        row.Slug,
			DisplayName: row.DisplayName,
			Status:      identity_domain.SchoolRequestStatus(row.Status),
			CreatedAt:   row.CreatedAt,
		})
	}

	return requests, nil
}
