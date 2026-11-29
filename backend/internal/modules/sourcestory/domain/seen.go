package domain

type Seen struct{ Boundary int64 }

func (s *Seen) Acknowledge(boundary int64) {
	if boundary > s.Boundary {
		s.Boundary = boundary
	}
}
