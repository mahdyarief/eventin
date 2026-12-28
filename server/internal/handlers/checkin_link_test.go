package handlers

import (
	"strings"
	"testing"
	"time"

	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

func TestValidateCheckinLink(t *testing.T) {
	now := time.Now()
	valid := models.PublicCheckinLink{Label: "Relawan", Gate: "Utama", ExpiresAt: now.Add(time.Hour)}
	if err := validateCheckinLink(valid, now); err != nil {
		t.Fatalf("valid link: %v", err)
	}
	cases := map[string]func(*models.PublicCheckinLink){
		"no label":        func(l *models.PublicCheckinLink) { l.Label = "" },
		"long label":      func(l *models.PublicCheckinLink) { l.Label = strings.Repeat("a", 101) },
		"no gate":         func(l *models.PublicCheckinLink) { l.Gate = "" },
		"already expired": func(l *models.PublicCheckinLink) { l.ExpiresAt = now.Add(-time.Second) },
		"expires now":     func(l *models.PublicCheckinLink) { l.ExpiresAt = now },
		"too long-lived":  func(l *models.PublicCheckinLink) { l.ExpiresAt = now.Add(maxCheckinLinkLifetime + time.Minute) },
	}
	for name, mutate := range cases {
		link := valid
		mutate(&link)
		if err := validateCheckinLink(link, now); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestPublicLinkScanActsAsGateStaffOfTheLinkEvent(t *testing.T) {
	link := models.ActiveCheckinLink{Gate: "Utama"}
	s := publicLinkScan(link)
	if s.FixedGate != "Utama" || s.GlobalRole != permission.EventRoleStaff || s.EventID != link.EventID || s.UserID != link.CreatedBy {
		t.Fatalf("publicLinkScan = %+v", s)
	}
}
