package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSeenAcknowledgmentPreservesFurthestBoundary(t *testing.T) {
	tests := []struct {
		name                    string
		current, incoming, want int64
	}{
		{"first acknowledgment", 0, 4, 4}, {"advances", 4, 8, 8}, {"identical", 4, 4, 4}, {"older", 4, 2, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			seen := Seen{Boundary: tt.current}
			// Act
			seen.Acknowledge(tt.incoming)
			// Assert
			require.Equal(t, tt.want, seen.Boundary)
		})
	}
}
