package identity_domain

import (
	"time"
	"uuid"
)

type SessionEntity struct {
	Token     string
	UserId    uuid.UUID
	UserEmail string
	Verified  bool
	ExpiresAt time.Time
}
