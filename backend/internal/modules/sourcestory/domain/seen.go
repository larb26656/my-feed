package domain

type Seen struct{ boundary int64 }

func NewSeen(boundary int64) Seen {
	return Seen{boundary: boundary}
}

func (s Seen) Boundary() int64 {
	return s.boundary
}

func (s *Seen) Acknowledge(boundary int64) {
	if boundary > s.boundary {
		s.boundary = boundary
	}
}
