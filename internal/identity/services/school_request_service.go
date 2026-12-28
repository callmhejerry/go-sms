package identity_service

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"uuid"

	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_repository "github.com/callmhejerry/go-sms/internal/identity/repository"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
)

var (
	InvalidEmailError = app_error.NewAppError(
		app_error.InvalidCode,
		"INVALID_EMAIL",
		"identity",
		"Invalid email address", nil)

	BlackListedSlugs    = []string{"admin", "www", "api", "app", "status"}
	ErrRequiredDocument = app_error.NewAppError(app_error.InvalidCode,
		"REQUIRED_DOCUMENTS",
		"identity",
		"required documents are not complete", nil)
)

var slugRe = regexp.MustCompile(`^[a-z0-9-]{3,30}$`)

type SchoolRequestService struct {
	schoolRequestRepo identity_repository.SchoolRequestRepository
}

func NewSchoolRequestService(
	schoolRequestRepo identity_repository.SchoolRequestRepository,
) *SchoolRequestService {
	return &SchoolRequestService{
		schoolRequestRepo: schoolRequestRepo,
	}
}

func (s *SchoolRequestService) CreateSchoolRequest(
	ctx context.Context,
	userId uuid.UUID,
	schoolDisplayName,
	schoolLegalName,
	schoolSlug string,
) (*identity_domain.SchoolRequestEntity, error) {
	invalidFields := make(map[string]string)

	if !slugRe.Match([]byte(schoolSlug)) {
		invalidFields["school_slug"] = "slug must be 3 to 30 characters, lowercase letters, digits and hyphens and must not be "
	} else if slices.Contains(BlackListedSlugs, schoolSlug) {
		invalidFields["school_slug"] = "slug is blacklisted, please choose another one. Blacklisted slugs: " + strings.Join(BlackListedSlugs, ", ")
	}
	if schoolDisplayName == "" || len(schoolDisplayName) < 3 {
		invalidFields["school_display_name"] = "length of school display name must be above 3"
	}
	if schoolLegalName == "" || len(schoolLegalName) < 3 {
		invalidFields["school_legal_name"] = "length of school legal name must be above 3"
	}

	if len(invalidFields) > 0 {
		return nil, app_error.ValidationError(invalidFields)
	}

	return s.schoolRequestRepo.CreateSchoolRequest(
		ctx, schoolLegalName,
		schoolDisplayName, schoolSlug, identity_domain.DRAFT,
		userId,
	)
}

func (s *SchoolRequestService) UploadSchoolRequestDocument(
	ctx context.Context,
	requestID uuid.UUID,
	userID uuid.UUID,
	storageProvider string,
	document identity_domain.SchoolRequestDocumentEntity,
) error {
	schoolRequest, err := s.schoolRequestRepo.GetSchoolRequestById(ctx, requestID)
	if err != nil {
		return err
	}
	if schoolRequest.CreatedBy != userID {
		return app_error.NewAppError(app_error.ForbiddenRequestCode, "FORBIDDEN_RESOURCE", "identity", "unauthorized access to resource", nil)
	}

	if !slices.Contains(identity_domain.RequiredDocuments, document.Type) {
		return app_error.ValidationError(map[string]string{"type": "Invalid document type"})
	}
	return s.schoolRequestRepo.AddSchoolRequestDocument(
		ctx,
		requestID, userID, identity_domain.DOCUMENT_UPLOADED,
		storageProvider, document,
	)
}

func (s *SchoolRequestService) SubmitSchoolRequest(
	ctx context.Context,
	requestID uuid.UUID,
) (*identity_domain.SchoolRequestEntity, error) {
	documents, err := s.schoolRequestRepo.GetSchoolRequestDocuments(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if len(identity_domain.RequiredDocuments) != len(documents) {
		return nil, app_error.BadRequest(err, "please submit all required documents")
	}
	for _, requiredDoc := range identity_domain.RequiredDocuments {
		if !slices.ContainsFunc(documents, func(doc identity_domain.SchoolRequestDocumentEntity) bool {
			return doc.Type == requiredDoc
		}) {
			return nil, app_error.BadRequest(err, "please submit all required documents")
		}
	}
	schoolRequest, err := s.schoolRequestRepo.UpdateSchoolRequestStatus(ctx, requestID, string(identity_domain.SUBMITTED))
	if err != nil {
		return nil, err
	}
	return schoolRequest, nil
}

func (s *SchoolRequestService) ListSchoolRequests(
	ctx context.Context,
	userID uuid.UUID,
) ([]identity_domain.SchoolRequestEntity, error) {
	return s.schoolRequestRepo.GetSchoolRequests(ctx, userID)
}
