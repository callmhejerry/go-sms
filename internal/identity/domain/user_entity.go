package identity_domain

import (
	"time"
	"uuid"

	identity_db "github.com/callmhejerry/go-sms/internal/identity/postgres/db"
)

type UserType string

const (
	TenantUser   UserType = "TENANT_USER"
	PlatformUser UserType = "PLATFORM_USER"
	Applicant    UserType = "APPLICANT_USER"
)

type UserEntity struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Type         UserType
	VerifiedAt   *time.Time
	CreatedAt    time.Time
}

func UserFromDb(user identity_db.User) *UserEntity {
	return &UserEntity{
		ID:           user.ID,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Type:         UserType(user.Type),
		VerifiedAt:   user.VerifiedAt,
		CreatedAt:    user.CreatedAt,
	}
}
