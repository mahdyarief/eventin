package repositories

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

type consumptionConfig struct {
	Enabled           bool
	PortionsPerPerson int
	FieldKey          string
	Note              string
}

type consumptionRow struct {
	SessionID      *uuid.UUID
	Area           string
	ApprovalStatus string
	CancelledAt    *time.Time
	IsFamily       bool
	Answers        map[string]any
}

type consumptionSessionInfo struct {
	ID    uuid.UUID
	Title string
}

func effectivePortionsPerPerson(portions int) int {
	if portions < models.MinConsumptionPortions {
		return models.MinConsumptionPortions
	}
	if portions > models.MaxConsumptionPortions {
		return models.MaxConsumptionPortions
	}
	return portions
}

func parseConsumptionString(raw string, base int) int {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "ya", "yes", "1", "perlu", "ikut", "ambil", "on", "checked":
		return base
	case "", "false", "tidak", "no", "0", "off":
		return 0
	default:
		n, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || n <= 0 {
			return 0
		}
		if n > models.MaxConsumptionPortions {
			return models.MaxConsumptionPortions
		}
		return n
	}
}

func resolveConsumptionPortions(cfg consumptionConfig, answers map[string]any) int {
	if !cfg.Enabled {
		return 0
	}
	base := effectivePortionsPerPerson(cfg.PortionsPerPerson)
	fieldKey := strings.TrimSpace(cfg.FieldKey)
	if fieldKey == "" {
		return base
	}
	raw, exists := answers[fieldKey]
	if !exists || raw == nil {
		return 0
	}
	switch v := raw.(type) {
	case bool:
		if v {
			return base
		}
		return 0
	case float64:
		if math.IsNaN(v) || v <= 0 {
			return 0
		}
		n := int(math.Floor(v))
		if n > models.MaxConsumptionPortions {
			return models.MaxConsumptionPortions
		}
		return n
	case int:
		if v <= 0 {
			return 0
		}
		if v > models.MaxConsumptionPortions {
			return models.MaxConsumptionPortions
		}
		return v
	case string:
		return parseConsumptionString(v, base)
	default:
		return 0
	}
}

func consumptionAreaRank(area string) int {
	switch area {
	case models.AreaIkhwan:
		return 0
	case models.AreaAkhwat:
		return 1
	default:
		return 2
	}
}

func buildConsumptionSummary(
	eventID uuid.UUID,
	cfg consumptionConfig,
	rows []consumptionRow,
	sessions []consumptionSessionInfo,
	generatedAt time.Time,
) models.EventConsumptionSummary {
	portionsPerPerson := effectivePortionsPerPerson(cfg.PortionsPerPerson)
	fieldKey := strings.TrimSpace(cfg.FieldKey)
	source := models.ConsumptionSourceDefault
	if fieldKey != "" {
		source = models.ConsumptionSourceFormField
	}

	sessionOrder := make([]*uuid.UUID, 0, len(sessions)+1)
	bySession := make(map[uuid.UUID]*models.ConsumptionSessionStat, len(sessions))
	for _, s := range sessions {
		id := s.ID
		stat := &models.ConsumptionSessionStat{SessionID: &id, Title: s.Title}
		bySession[id] = stat
		sessionOrder = append(sessionOrder, &id)
	}
	var unassignedSession *models.ConsumptionSessionStat
	getSessionStat := func(id *uuid.UUID) *models.ConsumptionSessionStat {
		if id == nil {
			if unassignedSession == nil {
				unassignedSession = &models.ConsumptionSessionStat{}
			}
			return unassignedSession
		}
		if existing, ok := bySession[*id]; ok {
			return existing
		}
		copyID := *id
		stat := &models.ConsumptionSessionStat{SessionID: &copyID}
		bySession[copyID] = stat
		sessionOrder = append(sessionOrder, &copyID)
		return stat
	}

	byArea := make(map[string]*models.ConsumptionAreaStat)
	getAreaStat := func(raw string) *models.ConsumptionAreaStat {
		area := strings.ToLower(strings.TrimSpace(raw))
		if existing, ok := byArea[area]; ok {
			return existing
		}
		stat := &models.ConsumptionAreaStat{Area: area}
		byArea[area] = stat
		return stat
	}

	summary := models.EventConsumptionSummary{
		EventID:           eventID,
		Enabled:           cfg.Enabled,
		PortionsPerPerson: portionsPerPerson,
		FieldKey:          fieldKey,
		Note:              strings.TrimSpace(cfg.Note),
		Source:            source,
		GeneratedAt:       generatedAt.UTC(),
	}

	for _, row := range rows {
		portions := resolveConsumptionPortions(cfg, row.Answers)
		sessionStat := getSessionStat(row.SessionID)
		areaStat := getAreaStat(row.Area)

		if row.CancelledAt != nil {
			summary.CancelledRegistrations++
			if portions > 0 {
				summary.CancelledRecipients++
				summary.CancelledPortions += portions
				sessionStat.CancelledPortions += portions
				areaStat.CancelledPortions += portions
			}
			continue
		}
		if row.ApprovalStatus == "pending" {
			summary.PendingRegistrations++
			continue
		}
		if row.ApprovalStatus != "approved" {
			continue
		}

		summary.ActiveRegistrations++
		sessionStat.ActiveRegistrations++
		areaStat.ActiveRegistrations++
		if row.IsFamily {
			summary.FamilyRegistrations++
		}
		if portions > 0 {
			summary.ActiveRecipients++
			summary.TotalPortions += portions
			sessionStat.ActiveRecipients++
			sessionStat.TotalPortions += portions
			areaStat.ActiveRecipients++
			areaStat.TotalPortions += portions
		}
	}

	sessionStats := make([]models.ConsumptionSessionStat, 0, len(sessionOrder)+1)
	for _, id := range sessionOrder {
		sessionStats = append(sessionStats, *bySession[*id])
	}
	if unassignedSession != nil {
		sessionStats = append(sessionStats, *unassignedSession)
	}
	summary.BySession = sessionStats

	areaStats := make([]models.ConsumptionAreaStat, 0, len(byArea))
	for _, stat := range byArea {
		areaStats = append(areaStats, *stat)
	}
	sort.Slice(areaStats, func(i, j int) bool {
		return consumptionAreaRank(areaStats[i].Area) < consumptionAreaRank(areaStats[j].Area)
	})
	summary.ByArea = areaStats

	return summary
}

func (r *EventRepository) EventConsumption(ctx context.Context, e models.Event) (models.EventConsumptionSummary, error) {
	sessions, err := r.queryConsumptionSessions(ctx, e.ID)
	if err != nil {
		return models.EventConsumptionSummary{}, err
	}
	rows, err := r.queryConsumptionRows(ctx, e.ID)
	if err != nil {
		return models.EventConsumptionSummary{}, err
	}
	cfg := consumptionConfig{
		Enabled:           e.ConsumptionEnabled,
		PortionsPerPerson: e.ConsumptionPortionsPerPerson,
		FieldKey:          e.ConsumptionFieldKey,
		Note:              e.ConsumptionNote,
	}
	return buildConsumptionSummary(e.ID, cfg, rows, sessions, time.Now()), nil
}

func (r *EventRepository) queryConsumptionSessions(ctx context.Context, eventID uuid.UUID) ([]consumptionSessionInfo, error) {
	rows, err := r.queryContext(ctx, `
		SELECT id, title
		FROM event_sessions
		WHERE event_id = $1
		ORDER BY sort_order, starts_at, id
	`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (consumptionSessionInfo, error) {
		var s consumptionSessionInfo
		err := row.Scan(&s.ID, &s.Title)
		return s, err
	})
}

func (r *EventRepository) queryConsumptionRows(ctx context.Context, eventID uuid.UUID) ([]consumptionRow, error) {
	rows, err := r.queryContext(ctx, `
		SELECT
			session_id,
			area,
			approval_status,
			cancelled_at,
			(registration_group_id IS NOT NULL) AS is_family,
			COALESCE(answers, '{}'::jsonb)
		FROM registrations
		WHERE event_id = $1
	`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (consumptionRow, error) {
		var item consumptionRow
		var rawAnswers []byte
		if err := row.Scan(&item.SessionID, &item.Area, &item.ApprovalStatus, &item.CancelledAt, &item.IsFamily, &rawAnswers); err != nil {
			return item, err
		}
		if len(rawAnswers) > 0 {
			_ = json.Unmarshal(rawAnswers, &item.Answers)
		}
		return item, nil
	})
}
