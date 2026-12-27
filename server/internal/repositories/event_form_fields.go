package repositories

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func scanEventFormField(row rowScanner) (models.EventFormField, error) {
	var f models.EventFormField
	var optionsRaw, showIfRaw, eligRaw []byte
	err := row.Scan(
		&f.ID, &f.EventID, &f.FieldKey, &f.Label, &f.FieldType, &f.Required,
		&f.Placeholder, &f.HelpText, &optionsRaw, &showIfRaw, &eligRaw, &f.SortOrder,
	)
	if err != nil {
		return f, err
	}
	if len(optionsRaw) > 0 {
		if err = json.Unmarshal(optionsRaw, &f.Options); err != nil {
			return f, err
		}
	}
	if f.Options == nil {
		f.Options = []string{}
	}
	if len(showIfRaw) > 0 {
		var cond models.FormCondition
		if err = json.Unmarshal(showIfRaw, &cond); err != nil {
			return f, err
		}
		f.ShowIf = &cond
	}
	if len(eligRaw) > 0 {
		var elig models.FormEligibility
		if err = json.Unmarshal(eligRaw, &elig); err != nil {
			return f, err
		}
		f.Eligibility = &elig
	}
	return f, nil
}

func (r *EventRepository) ListFormFields(ctx context.Context, eventID uuid.UUID) ([]models.EventFormField, error) {
	rows, err := r.queryContext(ctx, `
		SELECT id, event_id, field_key, label, field_type, required,
		       placeholder, help_text, options, show_if, eligibility, sort_order
		FROM event_form_fields
		WHERE event_id = $1
		ORDER BY sort_order, id`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanEventFormField)
}

func marshalNullableJSON(val any) (any, error) {
	if val == nil {
		return nil, nil
	}
	raw, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func insertFormFieldsTx(ctx context.Context, tx *sql.Tx, eventID uuid.UUID, fields []models.EventFormField) ([]models.EventFormField, error) {
	inserted := make([]models.EventFormField, 0, len(fields))
	for i, f := range fields {
		options := f.Options
		if options == nil {
			options = []string{}
		}
		optRaw, err := json.Marshal(options)
		if err != nil {
			return nil, err
		}
		var showIfArg any
		if f.ShowIf != nil {
			showIfArg, err = marshalNullableJSON(f.ShowIf)
			if err != nil {
				return nil, err
			}
		}
		var eligArg any
		if f.Eligibility != nil {
			eligArg, err = marshalNullableJSON(f.Eligibility)
			if err != nil {
				return nil, err
			}
		}
		order := f.SortOrder
		if order < 0 {
			order = i
		}
		row := tx.QueryRowContext(ctx, `
			INSERT INTO event_form_fields (
				event_id, field_key, label, field_type, required,
				placeholder, help_text, options, show_if, eligibility, sort_order
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			RETURNING id, event_id, field_key, label, field_type, required,
			          placeholder, help_text, options, show_if, eligibility, sort_order`,
			eventID, f.FieldKey, f.Label, f.FieldType, f.Required,
			f.Placeholder, f.HelpText, optRaw, showIfArg, eligArg, order,
		)
		out, err := scanEventFormField(row)
		if err != nil {
			return nil, err
		}
		inserted = append(inserted, out)
	}
	return inserted, nil
}

func (r *EventRepository) ReplaceFormFields(ctx context.Context, eventID uuid.UUID, fields []models.EventFormField) ([]models.EventFormField, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var exists uuid.UUID
	if err = tx.QueryRowContext(ctx, "SELECT id FROM events WHERE id=$1 FOR UPDATE", eventID).Scan(&exists); err != nil {
		return nil, translateNotFound("events", err)
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM event_form_fields WHERE event_id=$1", eventID); err != nil {
		return nil, err
	}
	inserted, err := insertFormFieldsTx(ctx, tx, eventID, fields)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return inserted, nil
}
