package identity_repository

import (
	"context"
	"uuid"

	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
)

type IdentityRepository interface {
	CreateSchool(
		ctx context.Context,
		id uuid.UUID, legalName, displayName, slug string,
	) (*identity_domain.SchoolEntity, error)

	CreateSchoolBranch(
		ctx context.Context,
		schoolId uuid.UUID,
		code, name, addressLine, city, state, lga string,
	) (*identity_domain.SchoolBranchEntity, error)
}
