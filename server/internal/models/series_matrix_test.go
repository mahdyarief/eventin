package models

import (
	"testing"
	"time"
)

func TestIsValidMaterialAccessPolicy(t *testing.T) {
	for _, p := range []string{MaterialAccessPublic, MaterialAccessAttended, MaterialAccessCatchUp} {
		if !IsValidMaterialAccessPolicy(p) {
			t.Errorf("expected %q to be valid", p)
		}
	}
	for _, p := range []string{"", "private", "PUBLIC"} {
		if IsValidMaterialAccessPolicy(p) {
			t.Errorf("expected %q to be invalid", p)
		}
	}
}

func TestIsSeriesEventCompleted(t *testing.T) {
	now := time.Now().UTC()
	if IsSeriesEventCompleted(EventStatusPublished, nil) {
		t.Error("published without completed_at should not be completed")
	}
	if !IsSeriesEventCompleted(EventStatusPublished, &now) {
		t.Error("published with completed_at should be completed")
	}
	if !IsSeriesEventCompleted(EventStatusArchived, nil) {
		t.Error("archived without completed_at should be completed")
	}
}

func TestComputeSeriesProgress(t *testing.T) {
	zero := ComputeSeriesProgress(0, 0, 0, 75, true)
	if zero.AttendancePercent != nil || zero.Eligible || zero.RequiredSessions != 0 || zero.Remaining != 0 {
		t.Fatalf("unexpected zero-session progress: %+v", zero)
	}

	p := ComputeSeriesProgress(2, 4, 3, 75, true)
	if p.AttendancePercent == nil || *p.AttendancePercent != 50 {
		t.Fatalf("expected 50%%, got %+v", p.AttendancePercent)
	}
	if p.RequiredSessions != 3 || p.Remaining != 1 || p.Eligible {
		t.Fatalf("unexpected 2/4 progress: %+v", p)
	}

	done := ComputeSeriesProgress(3, 4, 4, 75, true)
	if !done.Eligible || done.Remaining != 0 {
		t.Fatalf("expected eligible 3/4 progress: %+v", done)
	}

	disabled := ComputeSeriesProgress(4, 4, 4, 75, false)
	if disabled.Eligible {
		t.Fatalf("expected ineligible when certificate disabled: %+v", disabled)
	}
}
