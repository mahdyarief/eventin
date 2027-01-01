package repositories

import (
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

type portalSeriesRow struct {
	ID                     uuid.UUID
	Slug                   string
	Title                  string
	Description            string
	Syllabus               string
	IsPublic               bool
	CertificateEnabled     bool
	CertificateThreshold   int
	CertificateSignerName  string
	CertificateSignerTitle string
	ThemeColor             string
}

type portalSeriesEventRow struct {
	SeriesID    uuid.UUID
	EventID     uuid.UUID
	Position    int
	Slug        string
	Title       string
	Speaker     string
	Location    string
	StartsAt    time.Time
	Timezone    string
	HijriDate   string
	Price       int
	Status      string
	IsPrivate   bool
	CompletedAt *time.Time
}

type portalRegistrationRow struct {
	ID             uuid.UUID
	EventID        uuid.UUID
	Email          string
	Name           string
	ApprovalStatus string
	CancelledAt    *time.Time
	TicketID       *uuid.UUID
	TicketRevoked  *time.Time
	CheckedIn      bool
	CreatedAt      time.Time
}

type portalMaterialRow struct {
	ID           uuid.UUID
	EventID      uuid.UUID
	Title        string
	MaterialType string
	AccessPolicy string
	SortOrder    int
}

type portalIdentity struct {
	email string
	name  string
}

func newPortalIdentity(email, name string) portalIdentity {
	return portalIdentity{
		email: models.NormalizeEmail(email),
		name:  models.NormalizeAttendeeName(name),
	}
}

func isActiveApprovedRegistration(r portalRegistrationRow) bool {
	return r.ApprovalStatus == models.ApprovalStatusApproved &&
		r.CancelledAt == nil &&
		r.TicketID != nil &&
		r.TicketRevoked == nil
}

func isValidAttendance(r portalRegistrationRow) bool {
	return isActiveApprovedRegistration(r) && r.CheckedIn
}

func isCancelledOrRevoked(r portalRegistrationRow) bool {
	return r.CancelledAt != nil || r.TicketRevoked != nil
}

func registrationStateForRow(r portalRegistrationRow) string {
	switch {
	case r.CancelledAt != nil:
		return models.RegistrationStateCancelled
	case r.TicketRevoked != nil:
		return models.RegistrationStateRevoked
	case r.ApprovalStatus == models.ApprovalStatusPending:
		return models.RegistrationStatePending
	case r.ApprovalStatus == models.ApprovalStatusRejected:
		return models.RegistrationStateRejected
	case r.ApprovalStatus == models.ApprovalStatusApproved:
		return models.RegistrationStateApproved
	default:
		return models.RegistrationStateNone
	}
}

// pickBestRegistration selects the highest-priority registration for one event.
// Active replacements always win over cancelled or revoked rows.
func pickBestRegistration(regs []portalRegistrationRow) (best portalRegistrationRow, ok, hasValidAttended, onlyCancelled bool) {
	if len(regs) == 0 {
		return portalRegistrationRow{}, false, false, false
	}
	hasActive := false
	allCancelled := true
	bestIdx := 0
	bestRank := -1

	for i, r := range regs {
		if isValidAttendance(r) {
			hasValidAttended = true
		}
		if !isCancelledOrRevoked(r) {
			hasActive = true
			allCancelled = false
		}
		rank := registrationRank(r)
		if rank > bestRank {
			bestRank = rank
			bestIdx = i
		}
	}
	return regs[bestIdx], true, hasValidAttended, !hasActive && allCancelled
}

func registrationRank(r portalRegistrationRow) int {
	switch {
	case isValidAttendance(r):
		return 5
	case isActiveApprovedRegistration(r):
		return 4
	case r.ApprovalStatus == models.ApprovalStatusPending && r.CancelledAt == nil:
		return 3
	case r.ApprovalStatus == models.ApprovalStatusRejected && r.CancelledAt == nil:
		return 2
	case r.TicketRevoked != nil:
		return 1
	default:
		return 0
	}
}

func detectIdentityConflict(regs []portalRegistrationRow) bool {
	activeByEvent := make(map[uuid.UUID]int)
	for _, r := range regs {
		if isCancelledOrRevoked(r) {
			continue
		}
		if r.ApprovalStatus == models.ApprovalStatusRejected {
			continue
		}
		activeByEvent[r.EventID]++
		if activeByEvent[r.EventID] > 1 {
			return true
		}
	}
	return false
}

func resolvePersonRef(regs []portalRegistrationRow) (uuid.UUID, string) {
	if len(regs) == 0 {
		return uuid.Nil, ""
	}
	sorted := make([]portalRegistrationRow, len(regs))
	copy(sorted, regs)
	sort.Slice(sorted, func(i, j int) bool {
		if !sorted[i].CreatedAt.Equal(sorted[j].CreatedAt) {
			return sorted[i].CreatedAt.Before(sorted[j].CreatedAt)
		}
		return sorted[i].ID.String() < sorted[j].ID.String()
	})
	displayName := ""
	for _, r := range sorted {
		if trimmed := strings.TrimSpace(r.Name); trimmed != "" {
			displayName = trimmed
			break
		}
	}
	return sorted[0].ID, displayName
}

func hasActiveApprovedTicketInSeries(regs []portalRegistrationRow, eventsByID map[uuid.UUID]portalSeriesEventRow) bool {
	for _, r := range regs {
		ev, ok := eventsByID[r.EventID]
		if !ok || !models.IsCountedSeriesEventStatus(ev.Status) {
			continue
		}
		if isActiveApprovedRegistration(r) {
			return true
		}
	}
	return false
}

func publicSlugPtr(s portalSeriesRow, events []portalSeriesEventRow) *string {
	if !s.IsPublic || hasNonDraftPrivateEvent(events) {
		return nil
	}
	slug := s.Slug
	return &slug
}

func hasNonDraftPrivateEvent(events []portalSeriesEventRow) bool {
	for _, ev := range events {
		if ev.Status != models.EventStatusDraft && ev.IsPrivate {
			return true
		}
	}
	return false
}

func visibleSeriesEvents(events []portalSeriesEventRow) []portalSeriesEventRow {
	out := make([]portalSeriesEventRow, 0, len(events))
	for _, ev := range events {
		if ev.Status == models.EventStatusDraft {
			continue
		}
		out = append(out, ev)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Position != out[j].Position {
			return out[i].Position < out[j].Position
		}
		return out[i].EventID.String() < out[j].EventID.String()
	})
	return out
}

func certificateSummary(cert *models.SeriesCertificate) *models.SeriesCertificateSummary {
	if cert == nil {
		return nil
	}
	return &models.SeriesCertificateSummary{
		ID:                cert.ID,
		CertificateNumber: cert.CertificateNumber,
		IssuedAt:          cert.IssuedAt,
		AttendedCount:     cert.AttendedCount,
		TotalSessions:     cert.TotalSessions,
		AttendancePercent: cert.AttendancePercent,
	}
}

func buildMemberSeriesPersonDetail(
	series portalSeriesRow,
	events []portalSeriesEventRow,
	personRegs []portalRegistrationRow,
	materialsByEvent map[uuid.UUID][]portalMaterialRow,
	lastAccessByMaterial map[uuid.UUID]time.Time,
	cert *models.SeriesCertificate,
	now time.Time,
) (models.MemberSeriesDetail, int, int, *models.MemberNextMeeting) {
	visible := visibleSeriesEvents(events)
	eventsByID := make(map[uuid.UUID]portalSeriesEventRow, len(visible))
	regsByEvent := make(map[uuid.UUID][]portalRegistrationRow)
	for _, ev := range visible {
		eventsByID[ev.EventID] = ev
	}
	for _, r := range personRegs {
		regsByEvent[r.EventID] = append(regsByEvent[r.EventID], r)
	}

	personRef, displayName := resolvePersonRef(personRegs)
	conflict := detectIdentityConflict(personRegs)
	inPublicSeries := series.IsPublic && !hasNonDraftPrivateEvent(events)
	hasSeriesTicket := hasActiveApprovedTicketInSeries(personRegs, eventsByID)

	totalCounted := 0
	completedCount := 0
	attendedCount := 0
	missedCount := 0
	unreadMissedCount := 0
	var nextMeeting *models.MemberNextMeeting

	meetings := make([]models.MemberSeriesMeeting, 0, len(visible))
	for idx, ev := range visible {
		pos := idx + 1
		if models.IsCountedSeriesEventStatus(ev.Status) {
			totalCounted++
		}
		isCompleted := models.IsEventCompleted(ev.Status, ev.CompletedAt)
		if isCompleted && models.IsCountedSeriesEventStatus(ev.Status) {
			completedCount++
		}

		bestReg, hasReg, hasValidAttended, onlyCancelled := pickBestRegistration(regsByEvent[ev.EventID])
		regState := models.RegistrationStateNone
		if hasReg {
			regState = registrationStateForRow(bestReg)
		}
		hasValidReg := hasReg && (regState == models.RegistrationStateApproved || regState == models.RegistrationStatePending)
		status, regState, reason := models.ResolveMemberCellStatus(models.MemberCellInput{
			EventStatus:       ev.Status,
			StartsAt:          ev.StartsAt,
			CompletedAt:       ev.CompletedAt,
			Now:               now,
			HasValidAttended:  hasValidAttended,
			OnlyCancelledReg:  onlyCancelled,
			RegistrationState: regState,
		})
		if status == models.CellStatusAttended && models.IsCountedSeriesEventStatus(ev.Status) {
			attendedCount++
		}
		if status == models.CellStatusMissed {
			missedCount++
		}

		redacted := ev.IsPrivate && !hasValidReg
		meeting := models.MemberSeriesMeeting{
			EventID:           ev.EventID,
			Position:          pos,
			Slug:              ev.Slug,
			Title:             ev.Title,
			Speaker:           ev.Speaker,
			Location:          ev.Location,
			StartsAt:          ev.StartsAt,
			Timezone:          ev.Timezone,
			HijriDate:         ev.HijriDate,
			Price:             ev.Price,
			Status:            status,
			RegistrationState: regState,
			Reason:            reason,
			IsPrivate:         ev.IsPrivate,
			Redacted:          redacted,
			Materials:         []models.SeriesMaterialItem{},
		}
		if redacted {
			meeting.Slug = ""
			meeting.Title = "Pertemuan privat"
			meeting.Speaker = ""
			meeting.Location = ""
			meeting.Price = 0
			meetings = append(meetings, meeting)
			continue
		}

		if (status == models.CellStatusUpcoming || status == models.CellStatusOngoing) &&
			(nextMeeting == nil || ev.StartsAt.Before(nextMeeting.StartsAt)) {
			phase := models.ResolvePublicMeetingPhase(ev.Status, ev.StartsAt, ev.CompletedAt, now)
			nextMeeting = &models.MemberNextMeeting{
				EventID:   ev.EventID,
				Position:  pos,
				Slug:      ev.Slug,
				Title:     ev.Title,
				StartsAt:  ev.StartsAt,
				Timezone:  ev.Timezone,
				HijriDate: ev.HijriDate,
				Price:     ev.Price,
				Phase:     phase,
			}
		}

		for _, mat := range materialsByEvent[ev.EventID] {
			decision := models.EvaluateMaterialAccess(models.MaterialAccessCheckInput{
				Policy:                        mat.AccessPolicy,
				EventStatus:                   ev.Status,
				EventIsPrivate:                ev.IsPrivate,
				EventCompleted:                isCompleted,
				InSeries:                      true,
				InPublicSeries:                inPublicSeries,
				IsAuthenticated:               true,
				HasValidAttendance:            hasValidAttended,
				HasActiveApprovedTicketSeries: hasSeriesTicket,
				TargetRegistrationState:       regState,
				IdentityConflict:              conflict,
			})
			var lastAccessed *time.Time
			if ts, ok := lastAccessByMaterial[mat.ID]; ok {
				copyTS := ts
				lastAccessed = &copyTS
			}
			if status == models.CellStatusMissed && lastAccessed == nil {
				unreadMissedCount++
			}
			meeting.Materials = append(meeting.Materials, models.SeriesMaterialItem{
				ID:             mat.ID,
				Title:          mat.Title,
				MaterialType:   mat.MaterialType,
				AccessPolicy:   mat.AccessPolicy,
				CanOpen:        decision.Allowed,
				Reason:         decision.Reason,
				LastAccessedAt: lastAccessed,
			})
		}
		meetings = append(meetings, meeting)
	}

	progress := models.ComputeSeriesProgress(
		attendedCount,
		totalCounted,
		completedCount,
		series.CertificateThreshold,
		series.CertificateEnabled,
	)
	detail := models.MemberSeriesDetail{
		SeriesID:         series.ID,
		Title:            series.Title,
		Slug:             publicSlugPtr(series, events),
		Syllabus:         series.Syllabus,
		PersonRef:        personRef,
		Name:             displayName,
		IdentityConflict: conflict,
		Progress:         progress,
		Meetings:         meetings,
		Certificate:      certificateSummary(cert),
	}
	return detail, missedCount, unreadMissedCount, nextMeeting
}

func buildMemberSeriesCard(
	series portalSeriesRow,
	events []portalSeriesEventRow,
	regsByIdentity map[portalIdentity][]portalRegistrationRow,
	materialsByEvent map[uuid.UUID][]portalMaterialRow,
	lastAccessByPerson map[portalIdentity]map[uuid.UUID]time.Time,
	certsByIdentity map[portalIdentity]models.SeriesCertificate,
	now time.Time,
) models.MemberSeriesCard {
	identities := make([]portalIdentity, 0, len(regsByIdentity))
	for id := range regsByIdentity {
		identities = append(identities, id)
	}
	sort.Slice(identities, func(i, j int) bool {
		return identities[i].name < identities[j].name
	})

	people := make([]models.MemberSeriesPersonCard, 0, len(identities))
	for _, id := range identities {
		var certPtr *models.SeriesCertificate
		if c, ok := certsByIdentity[id]; ok {
			copyCert := c
			certPtr = &copyCert
		}
		detail, missed, unreadMissed, next := buildMemberSeriesPersonDetail(
			series,
			events,
			regsByIdentity[id],
			materialsByEvent,
			lastAccessByPerson[id],
			certPtr,
			now,
		)
		people = append(people, models.MemberSeriesPersonCard{
			PersonRef:         detail.PersonRef,
			Name:              detail.Name,
			Progress:          detail.Progress,
			MissedCount:       missed,
			UnreadMissedCount: unreadMissed,
			IdentityConflict:  detail.IdentityConflict,
			NextMeeting:       next,
			Certificate:       detail.Certificate,
		})
	}
	return models.MemberSeriesCard{
		ID:     series.ID,
		Title:  series.Title,
		Slug:   publicSlugPtr(series, events),
		People: people,
	}
}
