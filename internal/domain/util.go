package domain

import "time"

type Hasher interface {
	HashPassword(pass string) (string, error)
	CheckPasswordHash(pass, hash string) bool
}

type UUIDGenerator interface {
	NewString() string
}

type Clock interface {
	Now() time.Time
}
