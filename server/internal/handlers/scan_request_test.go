package handlers

import (
	"testing"

	"github.com/google/uuid"
)

func TestScanRequestID(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct {
		name    string
		key     string
		want    uuid.UUID
		invalid bool
	}{
		{"optional", "", uuid.Nil, false},
		{"valid", id.String(), id, false},
		{"invalid", "not-a-uuid", uuid.Nil, true},
		{"zero", uuid.Nil.String(), uuid.Nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := scanRequestID(tc.key)
			if got != tc.want || (err != nil) != tc.invalid {
				t.Fatalf("scanRequestID(%q) = %v, %v", tc.key, got, err)
			}
		})
	}
}
