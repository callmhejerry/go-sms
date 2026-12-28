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

	AddSchoolRequestDocument(
		ctx context.Context,
		requestID uuid.UUID,
		uploadedBy uuid.UUID,
		status identity_domain.SchoolRequestDocumentStatus,
		storageProvider string,
		doc identity_domain.SchoolRequestDocumentEntity,
	) error

	GetSchoolRequests(
		ctx context.Context,
		userID uuid.UUID,
	) ([]identity_domain.SchoolRequestEntity, error)

	GetSchoolRequestById(
		ctx context.Context,
		requestID uuid.UUID,
	) (*identity_domain.SchoolRequestEntity, error)

	GetSchoolRequestDocuments(
		ctx context.Context,
		requestID uuid.UUID,
	) ([]identity_domain.SchoolRequestDocumentEntity, error)

	UpdateSchoolRequestStatus(
		ctx context.Context,
		requestID uuid.UUID,
		status string,
	) (*identity_domain.SchoolRequestEntity, error)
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

func (r *SchoolRequestPostgresRepository) AddSchoolRequestDocument(
	ctx context.Context,
	requestID uuid.UUID,
	uploadedBy uuid.UUID,
	status identity_domain.SchoolRequestDocumentStatus,
	storageProvider string,
	doc identity_domain.SchoolRequestDocumentEntity,
) error {
	_, err := r.queries.CreateSchoolRequestDocument(ctx, identity_db.CreateSchoolRequestDocumentParams{
		RequestID:       requestID,
		Type:            string(doc.Type),
		UploadedBy:      uploadedBy,
		Status:          string(status),
		StorageKey:      doc.StorageKey,
		StorageProvider: storageProvider,
		FileName:        doc.FileName,
		SizeBytes:       doc.FileSize,
		ContentType:     doc.ContentType,
	})

	var pgErr *pgconn.PgError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &pgErr) && pgErr.Code == postgres.ForiegnKeyViolation:
		return app_error.NotFound(err, SCHOOL_REQUEST_NOT_FOUND, "no request with this id")
	default:
		return app_error.Internal(err, r.service)
	}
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

func (r *SchoolRequestPostgresRepository) GetSchoolRequestById(
	ctx context.Context,
	requestID uuid.UUID,
) (*identity_domain.SchoolRequestEntity, error) {
	row, err := r.queries.GetSchoolRequestByID(ctx, requestID)
	if err != nil {
		return nil, app_error.NotFound(err, SCHOOL_REQUEST_NOT_FOUND, "school request not found")
	}
	return identity_domain.SchoolRequestEntityFromDb(row), nil
}

func (r *SchoolRequestPostgresRepository) GetSchoolRequestDocuments(
	ctx context.Context,
	requestID uuid.UUID,
) ([]identity_domain.SchoolRequestDocumentEntity, error) {
	rows, err := r.queries.GetSchoolRequestDocuments(ctx, requestID)
	if err != nil {
		return nil, app_error.Internal(err, r.service)
	}

	documents := make([]identity_domain.SchoolRequestDocumentEntity, 0, len(rows))
	for _, row := range rows {
		documents = append(documents, identity_domain.SchoolRequestDocumentEntity{
			Type:        identity_domain.SchoolRequestDocumentType(row.Type),
			StorageKey:  row.StorageKey,
			FileName:    row.FileName,
			FileSize:    row.SizeBytes,
			ContentType: row.ContentType,
		})
	}
	return documents, nil
}

func (r *SchoolRequestPostgresRepository) UpdateSchoolRequestStatus(
	ctx context.Context,
	requestID uuid.UUID,
	status string,
) (*identity_domain.SchoolRequestEntity, error) {
	row, err := r.queries.ChangeSchoolRequestStatus(ctx, identity_db.ChangeSchoolRequestStatusParams{
		ID:     requestID,
		Status: status,
	})

	switch {
	case err == nil:
		return identity_domain.SchoolRequestEntityFromDb(row), nil
	case errors.Is(err, pgx.ErrNoRows):
		return nil, app_error.NotFound(err, SCHOOL_REQUEST_NOT_FOUND, "no request with this id")
	default:
		return nil, app_error.Internal(err, r.service)
	}
}
