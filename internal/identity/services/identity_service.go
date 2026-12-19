package identity_service

import (
	"context"

	identity_domain "github.com/callmhejerry/go-sms/internal/identity/domain"
	identity_repository "github.com/callmhejerry/go-sms/internal/identity/repository"
)

type IdentityService struct {
	repo identity_repository.IdentityRepository
}

func New(repo identity_repository.IdentityRepository) *IdentityService {
	return &IdentityService{
		repo: repo,
	}
}

func CreateSchool(
	ctx context.Context,
	name, slug string,
) (*identity_domain.SchoolEntity, error) {
	return nil, nil
}
