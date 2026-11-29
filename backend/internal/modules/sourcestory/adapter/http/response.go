package http

import "github.com/google/uuid"

type storyResponse struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	ProfileImageID string    `json:"profileImageId,omitempty"`
}
type acknowledgeResponse struct {
	Seen bool `json:"seen"`
}
