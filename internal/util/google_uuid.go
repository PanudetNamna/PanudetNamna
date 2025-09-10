package util

import "github.com/google/uuid"

type GoogleUUIDGenerator struct{}

func (g GoogleUUIDGenerator) NewString() string {
	return uuid.NewString()
}
