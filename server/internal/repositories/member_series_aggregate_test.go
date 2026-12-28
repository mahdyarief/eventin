package repositories

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestBuildMemberSeriesPersonDetailSpecExample(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	done1 := now.Add(-14 * 24 * time.Hour)
	done2 := now.Add(-7 * 24 * time.Hour)
	done3 := now.Add(-24 * time.Hour)

	seriesID := uuid.New()
	p1, p2, p3, p4 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	t1, t3 := uuid.New(), uuid.New()
	r1, r3 := uuid.New(), uuid.New()
	matWudu, matCatatan := uuid.New(), uuid.New()

	series := portalSeriesRow{
		ID:                   seriesID,
		Slug:                 "fiqih-dasar",
		Title:                "Fiqih Dasar",
		IsPublic:             true,
		CertificateEnabled:   true,
		CertificateThreshold: 75,
	}
	events := []portalSeriesEventRow{
		{SeriesID: seriesID, EventID: p1, Position: 1, Slug: "p1", Title: "P1", StartsAt: done1, Status: models.EventStatusArchived, CompletedAt: &done1},
		{SeriesID: seriesID, EventID: p2, Position: 2, Slug: "p2", Title: "P2", StartsAt: done2, Status: models.EventStatusClosed, CompletedAt: &done2},
		{SeriesID: seriesID, EventID: p3, Position: 3, Slug: "p3", Title: "P3", StartsAt: done3, Status: models.EventStatusClosed, CompletedAt: &done3},
		{SeriesID: seriesID, EventID: p4, Position: 4, Slug: "p4", Title: "P4", StartsAt: now.Add(7 * 24 * time.Hour), Status: models.EventStatusPublished},
	}
	regs := []portalRegistrationRow{
		{ID: r1, EventID: p1, Email: "keluarga@example.com", Name: "Aisyah", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t1, CheckedIn: true, CreatedAt: done1},
		{ID: r3, EventID: p3, Email: "KELUARGA@example.com", Name: "  aisyah  ", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t3, CheckedIn: true, CreatedAt: done3},
	}
	mats := map[uuid.UUID][]portalMaterialRow{
		p2: {
			{ID: matWudu, EventID: p2, Title: "Rekaman wudu", MaterialType: models.MaterialTypeRecording, AccessPolicy: models.MaterialAccessCatchUp},
			{ID: matCatatan, EventID: p2, Title: "Catatan praktik", MaterialType: models.MaterialTypePDF, AccessPolicy: models.MaterialAccessAttended},
		},
	}

	detail, missed, unreadMissed, next := buildMemberSeriesPersonDetail(series, events, regs, mats, nil, nil, now)
	if detail.PersonRef != r1 {
		t.Fatalf("person_ref = %v, want %v", detail.PersonRef, r1)
	}
	if detail.Progress.AttendedCount != 2 || detail.Progress.TotalSessions != 4 || detail.Progress.CompletedCount != 3 {
		t.Fatalf("unexpected progress counts: %+v", detail.Progress)
	}
	if detail.Progress.AttendancePercent == nil || *detail.Progress.AttendancePercent != 50 {
		t.Fatalf("attendance_percent = %v, want 50", detail.Progress.AttendancePercent)
	}
	if detail.Progress.RequiredSessions != 3 || detail.Progress.Remaining != 1 || detail.Progress.Eligible {
		t.Fatalf("unexpected threshold fields: %+v", detail.Progress)
	}
	if missed != 1 || unreadMissed != 2 {
		t.Fatalf("missed=%d unreadMissed=%d, want 1 and 2", missed, unreadMissed)
	}
	if next == nil || next.EventID != p4 {
		t.Fatalf("next meeting = %+v, want P4", next)
	}
	p2Meeting := detail.Meetings[1]
	if p2Meeting.Status != models.CellStatusMissed {
		t.Fatalf("P2 status = %q, want missed", p2Meeting.Status)
	}
	if !p2Meeting.Materials[0].CanOpen || p2Meeting.Materials[0].Reason != models.ReasonCatchUpAllowed {
		t.Fatalf("Rekaman wudu should be open via catch_up: %+v", p2Meeting.Materials[0])
	}
	if p2Meeting.Materials[1].CanOpen || p2Meeting.Materials[1].Reason != models.ReasonRequiresAttendance {
		t.Fatalf("Catatan praktik should require attendance: %+v", p2Meeting.Materials[1])
	}

	// After opening Rekaman wudu, unreadMissed drops to 1 and P2 remains missed.
	lastAccess := map[uuid.UUID]time.Time{matWudu: now}
	detailAfter, missedAfter, unreadAfter, _ := buildMemberSeriesPersonDetail(series, events, regs, mats, lastAccess, nil, now)
	if missedAfter != 1 || unreadAfter != 1 {
		t.Fatalf("after open missed=%d unread=%d, want 1 and 1", missedAfter, unreadAfter)
	}
	if detailAfter.Meetings[1].Status != models.CellStatusMissed {
		t.Fatalf("P2 must stay missed after opening recording")
	}
	if detailAfter.Meetings[1].Materials[0].LastAccessedAt == nil {
		t.Fatalf("expected last_accessed_at set on Rekaman wudu")
	}
}

func TestBuildMemberSeriesCardFamilySeparationAndIdentityConflict(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	seriesID, p1 := uuid.New(), uuid.New()
	t1, t2 := uuid.New(), uuid.New()
	rAisyah, rAhmad := uuid.New(), uuid.New()

	series := portalSeriesRow{ID: seriesID, Slug: "tauhid", Title: "Tauhid", IsPublic: true, CertificateEnabled: true, CertificateThreshold: 75}
	events := []portalSeriesEventRow{
		{SeriesID: seriesID, EventID: p1, Position: 1, Slug: "p1", Title: "P1", StartsAt: now.Add(-time.Hour), Status: models.EventStatusClosed, CompletedAt: &now},
	}
	regs := []portalRegistrationRow{
		{ID: rAisyah, EventID: p1, Email: "fam@example.com", Name: "Aisyah", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t1, CheckedIn: true, CreatedAt: now.Add(-2 * time.Hour)},
		{ID: rAhmad, EventID: p1, Email: "fam@example.com", Name: "Ahmad", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t2, CheckedIn: false, CreatedAt: now.Add(-time.Hour)},
	}
	grouped := groupRegistrationsByIdentity(regs)
	card := buildMemberSeriesCard(series, events, grouped, nil, nil, nil, now)
	if len(card.People) != 2 {
		t.Fatalf("expected 2 separate family identities, got %d", len(card.People))
	}
	if card.People[0].Name != "Ahmad" || card.People[0].Progress.AttendedCount != 0 {
		t.Fatalf("unexpected Ahmad card: %+v", card.People[0])
	}
	if card.People[1].Name != "Aisyah" || card.People[1].Progress.AttendedCount != 1 {
		t.Fatalf("unexpected Aisyah card: %+v", card.People[1])
	}

	// Duplicate active registrations for the same normalized name in the same event trigger identity_conflict.
	dupRegs := []portalRegistrationRow{
		{ID: uuid.New(), EventID: p1, Email: "fam@example.com", Name: "Aisyah  Putri", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t1, CreatedAt: now.Add(-2 * time.Hour)},
		{ID: uuid.New(), EventID: p1, Email: "FAM@example.com", Name: "aisyah putri", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t2, CreatedAt: now.Add(-time.Hour)},
	}
	if !detectIdentityConflict(dupRegs) {
		t.Fatal("expected identity_conflict for duplicate normalized name in same event")
	}
}

func TestBuildMemberSeriesRedactsPrivateEventWithoutRegistration(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	seriesID, p1, p2 := uuid.New(), uuid.New(), uuid.New()
	t1 := uuid.New()
	r1 := uuid.New()
	matSecret := uuid.New()

	series := portalSeriesRow{ID: seriesID, Slug: "rahasia", Title: "Seri Privat", IsPublic: false, CertificateEnabled: true, CertificateThreshold: 75}
	events := []portalSeriesEventRow{
		{SeriesID: seriesID, EventID: p1, Position: 1, Slug: "p1", Title: "Terbuka", StartsAt: now.Add(-time.Hour), Status: models.EventStatusPublished},
		{SeriesID: seriesID, EventID: p2, Position: 2, Slug: "secret-slug", Title: "Judul Rahasia", Location: "Ruang Rahasia", StartsAt: now.Add(time.Hour), Status: models.EventStatusPublished, IsPrivate: true},
	}
	regs := []portalRegistrationRow{
		{ID: r1, EventID: p1, Email: "a@example.com", Name: "A", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t1, CreatedAt: now.Add(-2 * time.Hour)},
	}
	mats := map[uuid.UUID][]portalMaterialRow{
		p2: {{ID: matSecret, EventID: p2, Title: "PDF Rahasia", MaterialType: models.MaterialTypePDF, AccessPolicy: models.MaterialAccessPublic}},
	}
	detail, _, _, _ := buildMemberSeriesPersonDetail(series, events, regs, mats, nil, nil, now)
	if detail.Slug != nil {
		t.Fatalf("expected hidden series slug to be nil, got %v", *detail.Slug)
	}
	m2 := detail.Meetings[1]
	if !m2.Redacted || m2.Title != "Pertemuan privat" || m2.Slug != "" || m2.Location != "" || len(m2.Materials) != 0 {
		t.Fatalf("expected private meeting redacted, got %+v", m2)
	}
}

func TestBuildMemberSeriesNextMeetingSkipsRedactedPrivateAndSortsByStartsAt(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	done1 := now.Add(-24 * time.Hour)
	seriesID, p1, p2, p3 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	t1 := uuid.New()
	r1 := uuid.New()

	series := portalSeriesRow{ID: seriesID, Slug: "seri-campur", Title: "Seri Campur", IsPublic: true, CertificateEnabled: true, CertificateThreshold: 75}
	p1Event := portalSeriesEventRow{SeriesID: seriesID, EventID: p1, Position: 1, Slug: "p1", Title: "Arsip", StartsAt: done1, Status: models.EventStatusArchived, CompletedAt: &done1}
	p2Event := portalSeriesEventRow{SeriesID: seriesID, EventID: p2, Position: 2, Slug: "secret-p2", Title: "Judul Privat P2", StartsAt: now.Add(time.Hour), Status: models.EventStatusPublished, IsPrivate: true}
	p3Event := portalSeriesEventRow{SeriesID: seriesID, EventID: p3, Position: 3, Slug: "public-p3", Title: "Publik P3", StartsAt: now.Add(48 * time.Hour), Status: models.EventStatusPublished}
	baseRegs := []portalRegistrationRow{
		{ID: r1, EventID: p1, Email: "a@example.com", Name: "A", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t1, CheckedIn: true, CreatedAt: done1},
	}

	// P1 arsip + P2 privat tanpa registrasi -> nextMeeting tidak boleh membocorkan P2.
	detailOnlyPrivate, _, _, nextOnlyPrivate := buildMemberSeriesPersonDetail(series, []portalSeriesEventRow{p1Event, p2Event}, baseRegs, nil, nil, nil, now)
	if nextOnlyPrivate != nil {
		t.Fatalf("expected nil nextMeeting when only upcoming meeting is redacted private, got %+v", nextOnlyPrivate)
	}
	if !detailOnlyPrivate.Meetings[1].Redacted || detailOnlyPrivate.Meetings[1].Slug != "" {
		t.Fatalf("expected P2 redacted, got %+v", detailOnlyPrivate.Meetings[1])
	}

	// P1 arsip + P2 privat tanpa registrasi + P3 publik -> nextMeeting harus P3.
	_, _, _, nextWithPublic := buildMemberSeriesPersonDetail(series, []portalSeriesEventRow{p1Event, p2Event, p3Event}, baseRegs, nil, nil, nil, now)
	if nextWithPublic == nil || nextWithPublic.EventID != p3 || nextWithPublic.Slug != "public-p3" || nextWithPublic.Title != "Publik P3" {
		t.Fatalf("expected nextMeeting to be P3, got %+v", nextWithPublic)
	}

	// Registrasi ditolak/dicabut/dibatalkan pada P2 privat tetap dianggap redacted dan tidak masuk nextMeeting.
	revokedAt := now.Add(-30 * time.Minute)
	cancelledAt := now.Add(-30 * time.Minute)
	t2 := uuid.New()
	invalidCases := []struct {
		name string
		reg  portalRegistrationRow
	}{
		{
			name: "rejected",
			reg:  portalRegistrationRow{ID: uuid.New(), EventID: p2, Email: "a@example.com", Name: "A", ApprovalStatus: models.ApprovalStatusRejected, CreatedAt: now.Add(-time.Hour)},
		},
		{
			name: "revoked",
			reg:  portalRegistrationRow{ID: uuid.New(), EventID: p2, Email: "a@example.com", Name: "A", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t2, TicketRevoked: &revokedAt, CreatedAt: now.Add(-time.Hour)},
		},
		{
			name: "cancelled",
			reg:  portalRegistrationRow{ID: uuid.New(), EventID: p2, Email: "a@example.com", Name: "A", ApprovalStatus: models.ApprovalStatusApproved, TicketID: &t2, CancelledAt: &cancelledAt, CreatedAt: now.Add(-time.Hour)},
		},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			regs := append(append([]portalRegistrationRow{}, baseRegs...), tc.reg)
			detail, _, _, next := buildMemberSeriesPersonDetail(series, []portalSeriesEventRow{p1Event, p2Event, p3Event}, regs, nil, nil, nil, now)
			if !detail.Meetings[1].Redacted || detail.Meetings[1].Slug != "" {
				t.Fatalf("%s: expected P2 redacted, got %+v", tc.name, detail.Meetings[1])
			}
			if next == nil || next.EventID != p3 {
				t.Fatalf("%s: expected nextMeeting to skip P2 and pick P3, got %+v", tc.name, next)
			}
		})
	}

	// Pemilihan nextMeeting harus berdasarkan starts_at terdekat, bukan position terkecil.
	p2Earlier := portalSeriesEventRow{SeriesID: seriesID, EventID: p2, Position: 2, Slug: "later-pos-later-time", Title: "Lebih Lama", StartsAt: now.Add(72 * time.Hour), Status: models.EventStatusPublished}
	p3Soon := portalSeriesEventRow{SeriesID: seriesID, EventID: p3, Position: 3, Slug: "sooner-event", Title: "Lebih Dekat", StartsAt: now.Add(2 * time.Hour), Status: models.EventStatusPublished}
	_, _, _, nextSorted := buildMemberSeriesPersonDetail(series, []portalSeriesEventRow{p1Event, p2Earlier, p3Soon}, baseRegs, nil, nil, nil, now)
	if nextSorted == nil || nextSorted.EventID != p3 {
		t.Fatalf("expected nextMeeting to pick earliest starts_at (P3), got %+v", nextSorted)
	}
}
