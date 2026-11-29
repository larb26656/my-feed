package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type Watermark struct {
	SourceID uuid.UUID `json:"sourceId"`
	Boundary int64     `json:"boundary"`
}

func (w Watermark) Encode() string {
	b, _ := json.Marshal(w)
	return base64.RawURLEncoding.EncodeToString(b)
}

func DecodeWatermark(token string) (Watermark, error) {
	var w Watermark
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return w, err
	}
	if err = json.Unmarshal(b, &w); err != nil {
		return w, err
	}
	if w.SourceID == uuid.Nil || w.Boundary < 0 {
		return w, fmt.Errorf("invalid watermark")
	}
	return w, nil
}
