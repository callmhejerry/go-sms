package identity_domain

import (
	"time"
	"uuid"

	identity_db "github.com/callmhejerry/go-sms/internal/identity/postgres/db"
)

type SchoolRequestStatus string
type SchoolRequestDocumentStatus string
type SchoolRequestDocumentType string

const (
	DRAFT            SchoolRequestStatus = "DRAFT"            // school has not submitted application document
	SUBMITTED        SchoolRequestStatus = "SUBMITTED"        // school has submitted the application and is under review
	VERIFIED         SchoolRequestStatus = "VERIFIED"         // school has been verified
	CHANGES_REQUIRED SchoolRequestStatus = "CHANGES_REQUIRED" // school's application needs a change
	REJECTED         SchoolRequestStatus = "REJECTED"         // schools application has been rejected
	FULFILLED        SchoolRequestStatus = "FULFILLED"        // school has successfully created their profile
)

const (
	DOCUMENT_UPLOADED SchoolRequestDocumentStatus = "UPLOADED"
	DOCUMENT_REJECTED SchoolRequestDocumentStatus = "REJECTED"
	DOCUMENT_APPROVED SchoolRequestDocumentStatus = "APPROVED"
)

const (
	CAC SchoolRequestDocumentType = "CAC"
)

var RequiredDocuments = []SchoolRequestDocumentType{CAC}

type SchoolRequestEntity struct {
	ID          uuid.UUID
	LegalName   string
	Slug        string
	DisplayName string
	Status      SchoolRequestStatus
	CreatedAt   time.Time
	CreatedBy   uuid.UUID
}

type SchoolRequestDocumentEntity struct {
	Type        SchoolRequestDocumentType
	StorageKey  string
	FileName    string
	FileSize    int64
	ContentType string
}

func SchoolRequestEntityFromDb(schoolRequest identity_db.SchoolRequest) *SchoolRequestEntity {
	return &SchoolRequestEntity{
		ID:          schoolRequest.ID,
		LegalName:   schoolRequest.LegalName,
		Slug:        schoolRequest.Slug,
		DisplayName: schoolRequest.DisplayName,
		Status:      SchoolRequestStatus(schoolRequest.Status),
		CreatedAt:   schoolRequest.CreatedAt,
		CreatedBy:   schoolRequest.CreatedBy,
	}
}
