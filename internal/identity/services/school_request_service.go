package identity_service

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"uuid"

	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_repository "github.com/callmhejerry/go-sms/internal/identity/repository"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
)

var (
	InvalidEmailError = app_error.NewAppError("INVALID_EMAIL", "Invalid email address", http.StatusUnprocessableEntity, nil)

	BlackListedSlugs = []string{"admin", "www", "api", "app", "status"}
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

	id := uuid.NewV7()
	return s.schoolRequestRepo.CreateSchoolRequest(
		ctx, id, schoolLegalName,
		schoolDisplayName, schoolSlug, identity_domain.DRAFT,
		userId,
	)
}
