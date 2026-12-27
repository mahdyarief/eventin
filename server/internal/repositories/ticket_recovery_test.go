package repositories

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
)

func TestBuildRecoveryQuery(t *testing.T) {
	t.Run("without registration_id rejects multi-ticket email ambiguity", func(t *testing.T) {
		query, hasRegID := buildRecoveryQuery(uuid.Nil)
		if hasRegID {
			t.Fatal("expected hasRegID=false when registrationID is nil")
		}
		if !strings.Contains(query, "NOT EXISTS (SELECT 1 FROM registrations other") {
			t.Fatalf("expected ambiguity guard when registrationID is nil, got:\n%s", query)
		}
		if strings.Contains(query, "r.id=$4") {
			t.Fatalf("did not expect r.id filter when registrationID is nil, got:\n%s", query)
		}
		if !strings.Contains(query, "c.status <> 'undone'") {
			t.Fatalf("expected undone check-ins to be ignored, got:\n%s", query)
		}
	})

	t.Run("with registration_id targets only selected family ticket after email check", func(t *testing.T) {
		regID := uuid.New()
		query, hasRegID := buildRecoveryQuery(regID)
		if !hasRegID {
			t.Fatal("expected hasRegID=true when registrationID is set")
		}
		if !strings.Contains(query, "lower(trim(r.email))=$2") {
			t.Fatalf("expected email verification filter, got:\n%s", query)
		}
		if !strings.Contains(query, "r.id=$4") {
			t.Fatalf("expected registration_id filter, got:\n%s", query)
		}
		if strings.Contains(query, "NOT EXISTS (SELECT 1 FROM registrations other") {
			t.Fatalf("did not expect ambiguity guard when registrationID is provided, got:\n%s", query)
		}
	})
}

func TestBuildMemberReplaceCondition(t *testing.T) {
	t.Run("without registration_id keeps ambiguity guard", func(t *testing.T) {
		cond, hasRegID := buildMemberReplaceCondition(uuid.Nil)
		if hasRegID {
			t.Fatal("expected hasRegID=false when registrationID is nil")
		}
		if !strings.Contains(cond, "NOT EXISTS(") {
			t.Fatalf("expected ambiguity guard, got: %s", cond)
		}
	})

	t.Run("with registration_id scopes update to selected ticket and email", func(t *testing.T) {
		cond, hasRegID := buildMemberReplaceCondition(uuid.New())
		if !hasRegID {
			t.Fatal("expected hasRegID=true when registrationID is set")
		}
		if cond != "lower(trim(r.email))=$2 AND r.id=$3" {
			t.Fatalf("unexpected condition: %s", cond)
		}
	})
}

func TestValidateMemberReplaceCount(t *testing.T) {
	if err := validateMemberReplaceCount(1, uuid.Nil); err != nil {
		t.Fatalf("single ticket should be allowed without registration_id, got %v", err)
	}
	if err := validateMemberReplaceCount(3, uuid.New()); err != nil {
		t.Fatalf("multi-ticket contact should be allowed with registration_id, got %v", err)
	}
	err := validateMemberReplaceCount(2, uuid.Nil)
	if err == nil {
		t.Fatal("expected conflict error when multiple tickets exist and registration_id is empty")
	}
	if status, _ := apperr.From(err); status != 409 {
		t.Fatalf("expected 409 Conflict, got %d", status)
	}
}
