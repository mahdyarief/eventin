package repositories

import (
	"strings"
	"testing"
)

func TestSessionRefsAndBlockMessage(t *testing.T) {
	if (sessionRefs{}).total() != 0 {
		t.Fatal("expected zero total for empty refs")
	}

	refs := sessionRefs{Registrations: 3, Waitlist: 1, Staff: 2}
	if refs.total() != 6 {
		t.Fatalf("total = %d, want 6", refs.total())
	}

	msg := sessionDeleteBlockMessage("Sesi Pagi", refs)
	for _, want := range []string{"Sesi Pagi", "3 registrasi", "1 daftar tunggu", "2 petugas"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected %q in message %q", want, msg)
		}
	}

	all := sessionRefs{Volunteers: 4, ScanLogs: 5}
	msgAll := sessionDeleteBlockMessage("", all)
	for _, want := range []string{"4 jadwal relawan", "5 log scan"} {
		if !strings.Contains(msgAll, want) {
			t.Fatalf("expected %q in message %q", want, msgAll)
		}
	}
}
