package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

type watermark struct {
	SourceID uuid.UUID `json:"sourceId"`
	Boundary int64     `json:"boundary"`
}

func (s *Service) watermarkMAC(payload []byte) []byte {
	mac := hmac.New(sha256.New, []byte(s.watermarkKey))
	mac.Write([]byte("my-feed:source-feed-watermark:v1:"))
	mac.Write(payload)
	return mac.Sum(nil)
}

func (s *Service) encodeWatermark(w watermark) string {
	payload, _ := json.Marshal(w)
	return base64.RawURLEncoding.EncodeToString(append(s.watermarkMAC(payload), payload...))
}

func (s *Service) ValidateWatermark(ctx context.Context, sourceID uuid.UUID, token string) (int64, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) <= sha256.Size {
		return 0, apperr.InvalidInput.New("invalid Source watermark")
	}
	signature, payload := raw[:sha256.Size], raw[sha256.Size:]
	var w watermark
	if !hmac.Equal(signature, s.watermarkMAC(payload)) || json.Unmarshal(payload, &w) != nil ||
		w.SourceID != sourceID || w.SourceID == uuid.Nil || w.Boundary < 0 {
		return 0, apperr.InvalidInput.New("invalid Source watermark")
	}
	latest, err := s.repo.SnapshotBoundary(ctx, sourceID)
	if err != nil {
		return 0, fmt.Errorf("get snapshot boundary: %w", err)
	}
	if w.Boundary > latest {
		return 0, apperr.InvalidInput.New("invalid Source watermark")
	}
	return w.Boundary, nil
}
