package repositories

import (
	"testing"

	"github.com/google/uuid"

	"eventin/internal/models"
)

// A link pins the gate over the creator's own assignment and still refuses
// tickets of another event or another gate.
func TestPinnedGateScopesALinkToOneEventAndGate(t *testing.T) {
	eventA, eventB := uuid.New(), uuid.New()
	session := uuid.New()
	creator := staffAccess{Role: "manager", AssignedGate: "Barat", AssignedSessionID: &session}
	access := pinGate(creator, "Utama")
	if access.AssignedGate != "Utama" || access.AssignedSessionID != nil || access.Role != "manager" {
		t.Fatalf("pinGate = %+v", access)
	}
	if got := pinGate(creator, ""); got.AssignedGate != "Barat" {
		t.Fatalf("empty gate changed access: %+v", got)
	}
	ticket := ticketCheckInMeta{
		EventID: eventA, EventStatus: models.EventStatusPublished,
		ApprovalStatus: models.ApprovalStatusApproved, HasTicket: true,
	}
	cases := map[string]struct {
		mutate func(*ticketCheckInMeta)
		want   string
	}{
		"same event, no ticket gate": {func(*ticketCheckInMeta) {}, models.ScanStatusAccepted},
		"same event and gate":        {func(m *ticketCheckInMeta) { m.Gate = "utama" }, models.ScanStatusAccepted},
		"another event":              {func(m *ticketCheckInMeta) { m.EventID = eventB }, models.ScanStatusWrongEvent},
		"another gate":               {func(m *ticketCheckInMeta) { m.Gate = "Barat" }, models.ScanStatusDenied},
	}
	for name, c := range cases {
		meta := ticket
		c.mutate(&meta)
		gate, status, _ := evaluateCheckInAccess(eventA, access, "Utama", meta)
		if status != c.want || gate != "Utama" {
			t.Errorf("%s: %s at %q, want %s", name, status, gate, c.want)
		}
	}
}
