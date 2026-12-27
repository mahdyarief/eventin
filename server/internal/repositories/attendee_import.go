package repositories

import (
	"context"
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/models"
)

const (
	ImportStatusValid             = "valid"
	ImportStatusImported          = "imported"
	ImportStatusInvalid           = "invalid"
	ImportStatusDuplicateFile     = "duplicate_file"
	ImportStatusDuplicateExisting = "duplicate_existing"
	ImportStatusOverQuota         = "over_quota"
)

func classifyImportRows(filename string, raw []models.AttendeeImportRow, capacity, registered int, existing map[string]struct{}) models.AttendeeImportSummary {
	remaining := capacity - registered
	if remaining < 0 {
		remaining = 0
	}
	summary := models.AttendeeImportSummary{
		Filename:   filename,
		TotalRows:  len(raw),
		Capacity:   capacity,
		Registered: registered,
		Remaining:  remaining,
		Rows:       make([]models.AttendeeImportRow, 0, len(raw)),
	}
	seen := make(map[string]struct{}, len(raw))
	available := remaining

	for _, item := range raw {
		row := models.AttendeeImportRow{
			Row:   item.Row,
			Name:  strings.TrimSpace(item.Name),
			Email: strings.ToLower(strings.TrimSpace(item.Email)),
			Phone: strings.TrimSpace(item.Phone),
		}
		if reason := validateImportRow(row); reason != "" {
			row.Status = ImportStatusInvalid
			row.Reason = reason
			summary.InvalidCount++
			summary.Rows = append(summary.Rows, row)
			continue
		}
		if _, dup := seen[row.Email]; dup {
			row.Status = ImportStatusDuplicateFile
			row.Reason = "Email duplikat di dalam file."
			summary.DuplicateCount++
			summary.Rows = append(summary.Rows, row)
			continue
		}
		seen[row.Email] = struct{}{}
		if _, dup := existing[row.Email]; dup {
			row.Status = ImportStatusDuplicateExisting
			row.Reason = "Email sudah terdaftar pada acara ini."
			summary.DuplicateCount++
			summary.Rows = append(summary.Rows, row)
			continue
		}
		if available <= 0 {
			row.Status = ImportStatusOverQuota
			row.Reason = "Melebihi sisa kuota acara."
			summary.OverQuotaCount++
			summary.Rows = append(summary.Rows, row)
			continue
		}
		available--
		row.Status = ImportStatusValid
		summary.ValidCount++
		summary.Rows = append(summary.Rows, row)
	}
	return summary
}

func validateImportRow(row models.AttendeeImportRow) string {
	if row.Name == "" {
		return "Nama wajib diisi."
	}
	if len(row.Name) > 150 {
		return "Nama maksimal 150 karakter."
	}
	addr, err := mail.ParseAddress(row.Email)
	if err != nil || addr.Address != row.Email || len(row.Email) > 254 {
		return "Email tidak valid."
	}
	if len(row.Phone) > 32 {
		return "Nomor telepon maksimal 32 karakter."
	}
	return ""
}

const activeImportRegistrationsCountSQL = `SELECT count(*) FROM registrations WHERE event_id=$1 AND approval_status IN ('pending','approved') AND cancelled_at IS NULL`

func (r *EventRepository) PreviewAttendeeImport(ctx context.Context, eventID uuid.UUID, filename string, raw []models.AttendeeImportRow) (models.AttendeeImportSummary, error) {
	var capacity int
	if err := r.DB.QueryRowContext(ctx, `SELECT capacity FROM events WHERE id=$1`, eventID).Scan(&capacity); err != nil {
		return models.AttendeeImportSummary{}, translateNotFound("events", err)
	}
	var registered int
	if err := r.DB.QueryRowContext(ctx, activeImportRegistrationsCountSQL, eventID).Scan(&registered); err != nil {
		return models.AttendeeImportSummary{}, err
	}
	rows, err := r.queryContext(ctx, `SELECT lower(trim(email)) FROM registrations WHERE event_id=$1`, eventID)
	if err != nil {
		return models.AttendeeImportSummary{}, err
	}
	existing, err := collectEmailSet(rows)
	if err != nil {
		return models.AttendeeImportSummary{}, err
	}
	return classifyImportRows(filename, raw, capacity, registered, existing), nil
}

func (r *EventRepository) CommitAttendeeImport(ctx context.Context, eventID uuid.UUID, filename string, raw []models.AttendeeImportRow, newCreds func() (token, code string)) (models.AttendeeImportSummary, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.AttendeeImportSummary{}, err
	}
	defer tx.Rollback()

	var capacity int
	if err = tx.QueryRowContext(ctx, `SELECT capacity FROM events WHERE id=$1 FOR UPDATE`, eventID).Scan(&capacity); err != nil {
		return models.AttendeeImportSummary{}, translateNotFound("events", err)
	}
	// Count in a separate statement so a lock wait cannot leave a stale MVCC snapshot.
	var registered int
	if err = tx.QueryRowContext(ctx, activeImportRegistrationsCountSQL, eventID).Scan(&registered); err != nil {
		return models.AttendeeImportSummary{}, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT lower(trim(email)) FROM registrations WHERE event_id=$1`, eventID)
	if err != nil {
		return models.AttendeeImportSummary{}, err
	}
	existing, err := collectEmailSet(rows)
	if err != nil {
		return models.AttendeeImportSummary{}, err
	}

	summary := classifyImportRows(filename, raw, capacity, registered, existing)
	for i := range summary.Rows {
		if summary.Rows[i].Status != ImportStatusValid {
			continue
		}
		row := &summary.Rows[i]
		var regID uuid.UUID
		err = tx.QueryRowContext(ctx, `INSERT INTO registrations(event_id,name,email,phone) VALUES($1,$2,$3,$4) RETURNING id`,
			eventID, row.Name, row.Email, row.Phone).Scan(&regID)
		if err != nil {
			return models.AttendeeImportSummary{}, err
		}
		token, code := newCreds()
		encToken, encCode, err := r.encryptTicketCreds(token, code)
		if err != nil {
			return models.AttendeeImportSummary{}, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO tickets(registration_id,token_hash,code_hash,token,code) VALUES($1,$2,$3,$4,$5)`,
			regID, digest(token), digest(code), encToken, encCode); err != nil {
			return models.AttendeeImportSummary{}, err
		}
		row.Status = ImportStatusImported
		summary.ImportedCount++
	}
	summary.ValidCount = 0
	summary.Registered = registered + summary.ImportedCount
	summary.Remaining = capacity - summary.Registered
	if summary.Remaining < 0 {
		summary.Remaining = 0
	}
	if err = tx.Commit(); err != nil {
		return models.AttendeeImportSummary{}, err
	}
	return summary, nil
}

type rowsLike interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close() error
}

func collectEmailSet(rows rowsLike) (map[string]struct{}, error) {
	defer rows.Close()
	set := make(map[string]struct{})
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		set[email] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return set, nil
}
