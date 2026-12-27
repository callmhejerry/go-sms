package identity_service

import (
	"context"
	"fmt"
	"regexp"
	"unicode/utf8"

	"github.com/alexedwards/argon2id"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
)

var (
	uppercase = regexp.MustCompile(`[A-Z]`)
	lowercase = regexp.MustCompile(`[a-z]`)
	special   = regexp.MustCompile(`[^A-Za-z0-9]`)
)

type Param struct {
	Memory  uint32
	Time    uint32
	Threads uint8
}

type Hasher struct {
	params Param
	slots  chan struct{}
}

const (
	saltLength = 16
	keyLength  = 32
)

var Default = Param{Memory: 64 * 1024, Time: 3, Threads: 4}

func NewPasswordHasher(p Param, atOnce int) *Hasher {
	return &Hasher{params: p, slots: make(chan struct{}, atOnce)}
}

func (h *Hasher) HashPassword(ctx context.Context, password string) (string, error) {
	passwordHash, err := h.key(ctx, password)
	if err != nil {
		return "", app_error.Internal(fmt.Errorf("Hash Password: %w", err), "identity")
	}
	return passwordHash, nil
}

func (h *Hasher) CheckPassword(password, passwordHash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, passwordHash)
	if err != nil {
		return false, app_error.Internal(fmt.Errorf("CheckPassword: %w", err), "identity")
	}
	return match, nil
}

func (h *Hasher) key(ctx context.Context, password string) (string, error) {
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return argon2id.CreateHash(password, &argon2id.Params{
		Memory:      h.params.Memory,
		Iterations:  h.params.Time,
		Parallelism: h.params.Threads,
		SaltLength:  saltLength,
		KeyLength:   keyLength,
	})
}

func (h *Hasher) ValidPassword(s string) bool {
	return utf8.RuneCountInString(s) >= 8 &&
		uppercase.MatchString(s) &&
		lowercase.MatchString(s) &&
		special.MatchString(s)
}
