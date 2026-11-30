package domain

import (
	"slices"

	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
)

const PinLimit = 10

type Pins struct {
	ids      []uuid.UUID
	revision int64
}

func NewPins(ids []uuid.UUID, revision int64) *Pins {
	return &Pins{ids: slices.Clone(ids), revision: revision}
}
func (p *Pins) IDs() []uuid.UUID { return slices.Clone(p.ids) }
func (p *Pins) Revision() int64  { return p.revision }
func (p *Pins) Pin(id uuid.UUID) error {
	if slices.Contains(p.ids, id) {
		return nil
	}
	if len(p.ids) >= PinLimit {
		return ErrPinLimit.New("You can pin up to 10 Sources. Unpin another Source first.")
	}
	p.ids = append(p.ids, id)
	p.revision++
	return nil
}

func (p *Pins) Unpin(id uuid.UUID) {
	index := slices.Index(p.ids, id)
	if index < 0 {
		return
	}
	p.ids = slices.Delete(p.ids, index, index+1)
	p.revision++
}

func (p *Pins) Replace(ids []uuid.UUID, revision int64) error {
	if revision != p.revision {
		return ErrPinsStale.New("Pinned Sources changed on another device. Load the latest pins and edit again.")
	}
	if len(ids) > PinLimit {
		return ErrPinLimit.New("You can pin up to 10 Sources. Unpin another Source first.")
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if id == uuid.Nil || seen[id] {
			return apperr.InvalidInput.New("Pinned Source IDs must be unique and valid")
		}
		if !slices.Contains(p.ids, id) {
			return apperr.InvalidInput.New("Add new pins through Manage Sources")
		}
		seen[id] = true
	}
	if slices.Equal(p.ids, ids) {
		return nil
	}
	p.ids = slices.Clone(ids)
	p.revision++
	return nil
}
