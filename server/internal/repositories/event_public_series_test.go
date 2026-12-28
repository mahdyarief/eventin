package repositories

import (
	"strings"
	"testing"
)

func TestPublicEventSeries(t *testing.T) {
	slug, title, position := "fiqih", "Kajian Fiqih", 2
	got := publicEventSeries(&slug, &title, &position)
	if got == nil || got.Slug != slug || got.Title != title || got.Position != position {
		t.Fatalf("publicEventSeries() = %+v, want slug/title/position set", got)
	}
	for name, args := range map[string][3]any{
		"no series":    {(*string)(nil), (*string)(nil), (*int)(nil)},
		"missing slug": {(*string)(nil), &title, &position},
	} {
		if got := publicEventSeries(args[0].(*string), args[1].(*string), args[2].(*int)); got != nil {
			t.Fatalf("%s: publicEventSeries() = %+v, want nil", name, got)
		}
	}
}

func TestPublicEventSeriesJoinHidesNonPublicSeries(t *testing.T) {
	for _, guard := range []string{
		"s.is_public=true",
		"s.deleted_at IS NULL",
		"he.status<>'draft' AND he.is_private=true",
	} {
		if !strings.Contains(publicEventSeriesJoin, guard) {
			t.Fatalf("publicEventSeriesJoin lacks guard %q", guard)
		}
	}
	for _, query := range []string{publicAgendaEventsWithSeries, publicEventsWithSeries} {
		if !strings.Contains(query, publicEventSeriesJoin) || !strings.Contains(query, publicEventSeriesColumns) {
			t.Fatal("public event queries must select series through the guarded join")
		}
	}
}
