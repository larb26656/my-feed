package api

import "context"

// Storage persists immutable objects under caller-owned relative keys.
// Upload validation and key prefixes belong to the calling module.
type Storage interface {
	Save(context.Context, string, []byte) error
	Read(context.Context, string) ([]byte, error)
	Delete(context.Context, string) error
}
