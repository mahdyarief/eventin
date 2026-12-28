package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/repositories"
)

// accessAuditPageSize is the fixed page size of the audit log.
const accessAuditPageSize = 50

// ListAudit answers GET /admin/access-audit?target=&actor=&cursor=. The
// metadata's next_cursor is empty on the last page.
func (h *adminAccessHandler) ListAudit(c fiber.Ctx) error {
	var q dtos.AccessAuditQuery
	if err := lib.ValidateRequestQuery(c, &q); err != nil {
		return err
	}

	// One extra row tells whether another page follows.
	logs, err := h.repo().ListAudit(c.Context(), repositories.AuditFilter{
		TargetID: optionalUUID(q.Target), ActorID: optionalUUID(q.Actor), Cursor: optionalUUID(q.Cursor),
		Limit: accessAuditPageSize + 1,
	})
	if err != nil {
		return err
	}

	next := ""
	if len(logs) > accessAuditPageSize {
		logs = logs[:accessAuditPageSize]
		next = logs[len(logs)-1].ID.String()
	}
	return dtos.List(c, logs, dtos.Metadata{"limit": accessAuditPageSize, "next_cursor": next})
}

// optionalUUID parses an already validated optional id; empty is nil.
func optionalUUID(s string) *uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return nil
	}
	return &id
}
