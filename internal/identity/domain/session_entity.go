package identity_domain

import (
	"time"
)

type SessionEntity struct {
	Token     string
	ExpiresAt time.Time
	User      UserEntity
}
