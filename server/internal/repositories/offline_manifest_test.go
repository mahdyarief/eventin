package repositories

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"eventin/internal/models"
)

func TestOfflineTicketStatus(t *testing.T) {
	cases := []struct {
		name string
		row  offlineTicketRow
		want string
	}{
		{"fresh ticket", offlineTicketRow{}, models.OfflineTicketActive},
		{"undone check-in is active again", offlineTicketRow{checkInState: models.CheckInStateUndone}, models.OfflineTicketActive},
		{"checked in", offlineTicketRow{checkInState: models.CheckInStateCheckedIn}, models.OfflineTicketCheckedIn},
		{"checked out still attended", offlineTicketRow{checkInState: models.CheckInStateCheckedOut}, models.OfflineTicketCheckedIn},
		{"revoked beats check-in", offlineTicketRow{revoked: true, checkInState: models.CheckInStateCheckedIn}, models.OfflineTicketRevoked},
		{"cancelled beats revoked", offlineTicketRow{cancelled: true, revoked: true}, models.OfflineTicketCancelled},
	}
	for _, tc := range cases {
		if got := offlineTicketStatus(tc.row); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestNameInitials(t *testing.T) {
	cases := map[string]string{
		"":                       "",
		"  budi   santoso ":      "B.S.",
		"Siti":                   "S.",
		"ahmad bin abdul rahman": "A.B.A.",
		"élodie ñúñez":           "É.Ñ.",
	}
	for in, want := range cases {
		if got := nameInitials(in); got != want {
			t.Errorf("nameInitials(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestToOfflineManifestTicketHidesSecrets(t *testing.T) {
	code := "ABCDEFGH2345"
	row := offlineTicketRow{
		codeHash:  digest(code),
		tokenHash: digest("raw-qr-token"),
		name:      "Budi Santoso",
		gate:      "A",
		updatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("WIB", 7*3600)),
	}
	got := toOfflineManifestTicket(row)
	sum := sha256.Sum256([]byte(code))
	if got.CodeHash != hex.EncodeToString(sum[:]) {
		t.Errorf("code hash %q is not the hex SHA-256 of the normalized code", got.CodeHash)
	}
	if got.Initials != "B.S." || got.Status != models.OfflineTicketActive || got.Gate != "A" {
		t.Errorf("unexpected ticket %+v", got)
	}
	if got.UpdatedAt.Location() != time.UTC {
		t.Error("updated_at must be UTC")
	}
}
