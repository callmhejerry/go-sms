package identity_domain

import (
	"time"
	"uuid"

	identity_db "github.com/callmhejerry/go-sms/internal/identity/postgres/db"
)

type SchoolRequestStatus string

const (
	DRAFT            SchoolRequestStatus = "DRAFT"
	SUBMITTED        SchoolRequestStatus = "SUBMITTED"
	UNDER_REVIEW     SchoolRequestStatus = "UNDER_REVIEW"
	VERIFIED         SchoolRequestStatus = "VERIFIED"
	CHANGES_REQUIRED SchoolRequestStatus = "CHANGES_REQUIRED"
	REJECTED         SchoolRequestStatus = "REJECTED"
	FULFILLED        SchoolRequestStatus = "FULFILLED"
)

type SchoolRequestEntity struct {
	ID          uuid.UUID
	LegalName   string
	Slug        string
	DisplayName string
	Status      SchoolRequestStatus
	CreatedAt   time.Time
}

func SchoolRequestEntityFromDb(schoolRequest identity_db.SchoolRequest) *SchoolRequestEntity {
	return &SchoolRequestEntity{
		ID:          schoolRequest.ID,
		LegalName:   schoolRequest.LegalName,
		Slug:        schoolRequest.Slug,
		DisplayName: schoolRequest.DisplayName,
		Status:      SchoolRequestStatus(schoolRequest.Status),
	}
}
