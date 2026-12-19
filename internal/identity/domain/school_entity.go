package identity_domain

import (
	"time"
	"uuid"
)

type SchoolEntity struct {
	ID          uuid.UUID
	LegalName   string
	Slug        string
	DisplayName string
	CreatedAt   time.Time
}

type SchoolBranchEntity struct {
	ID          uuid.UUID
	SchoolID    uuid.UUID
	Name        string
	Code        string
	AddressLine string
	State       string
	City        string
	Lga         string
	CreatedAt   time.Time
}
