package repositories

import (
	"context"
	"database/sql"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
)

// DeletedUserName replaces every name of an anonymized account.
const DeletedUserName = "Pengguna Dihapus"

const auditUserSelfDelete = "user.self_delete"

// ErrConfirmEmailMismatch refuses a deletion whose typed email is not the account's.
var ErrConfirmEmailMismatch = apperr.New(apperr.KindBadRequest, "Email konfirmasi tidak cocok dengan email akun.")

// confirmsEmail reports whether the typed email names the account, ignoring
// case and surrounding spaces as sign-in does.
func confirmsEmail(accountEmail, typed string) bool {
	typed = strings.ToLower(strings.TrimSpace(typed))
	return typed != "" && typed == strings.ToLower(strings.TrimSpace(accountEmail))
}

// anonymizedEmail is unique per account, so the UNIQUE email columns hold,
// and on the reserved .invalid TLD, so no mail can ever be sent to it.
func anonymizedEmail(uid uuid.UUID) string {
	return "deleted+" + uid.String() + "@deleted.invalid"
}

// DeleteOwnAccount anonymizes the caller's account (UU PDP right to erasure):
// names, emails, WhatsApp numbers and form answers in registrations and
// waitlist entries become placeholders, sign-in credentials go, and the user
// is disabled. Rows stay so event counts and check-in history keep adding
// up. The audit row records the action only, never the old email.
func (r *AccessRepository) DeleteOwnAccount(ctx context.Context, meta AuditMeta, confirmEmail string) error {
	uid := meta.ActorID
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		// Same lock order as UpdateUser, so the last-super-user rule holds
		// under concurrent changes.
		activeSuperusers, err := lockActiveSuperusers(ctx, tx)
		if err != nil {
			return err
		}
		var email string
		var verified, activeSuperuser bool
		err = tx.QueryRowContext(ctx, `
			SELECT a.email, coalesce(a.email_verified, false), r.is_superuser AND u.disabled_at IS NULL
			FROM users u JOIN roles r ON r.id = u.role_id JOIN authula.users a ON a.id = u.id
			WHERE u.id = $1 FOR UPDATE OF u`, uid).Scan(&email, &verified, &activeSuperuser)
		if err != nil {
			return translateNotFound("users", err)
		}
		if !confirmsEmail(email, confirmEmail) {
			return ErrConfirmEmailMismatch
		}
		if err := permission.KeepsActiveSuperuser(activeSuperusers, activeSuperuser); err != nil {
			return err
		}
		// Guest tickets belong to an email only once it is verified (see
		// VerifiedEmail); an unverified address may be someone else's.
		if verified {
			if err := anonymizeGuestRows(ctx, tx, email, anonymizedEmail(uid)); err != nil {
				return err
			}
		}
		if err := anonymizeUser(ctx, tx, uid); err != nil {
			return err
		}
		return insertAudit(ctx, tx, meta, auditUserSelfDelete, auditTargetUser, uid, nil, nil)
	})
	if err == nil {
		r.Invalidate(uid)
	}
	return err
}

// anonymizeGuestRows scrubs the registrations and waitlist entries made
// under the account's email.
func anonymizeGuestRows(ctx context.Context, tx *sql.Tx, email, redacted string) error {
	for _, table := range []string{"registrations", "waitlist_entries"} {
		_, err := tx.ExecContext(ctx, `
			UPDATE `+table+` SET name = $2, email = $3, phone = '', answers = '{}'::jsonb
			WHERE lower(trim(email)) = lower(trim($1))`, email, DeletedUserName, redacted)
		if err != nil {
			return err
		}
	}
	return nil
}

// anonymizeUser scrubs the Authula user and its mirror, and drops the
// credentials and pending email tokens. Both user rows change here: the
// mirror hook does not see direct SQL, and Reconcile copies Authula back.
func anonymizeUser(ctx context.Context, tx *sql.Tx, uid uuid.UUID) error {
	redacted := anonymizedEmail(uid)
	stmts := []struct {
		query string
		args  []any
	}{
		{`DELETE FROM authula.verifications WHERE user_id = $1
		    OR identifier IN (SELECT email FROM authula.users WHERE id = $1)`, []any{uid}},
		{`DELETE FROM authula.accounts WHERE user_id = $1`, []any{uid}},
		{`UPDATE authula.users SET name = $2, email = $3, email_verified = false, image = NULL, updated_at = now()
		  WHERE id = $1`, []any{uid, DeletedUserName, redacted}},
		{`UPDATE users SET name = $2, email = $3, image = NULL, disabled_at = coalesce(disabled_at, now()), updated_at = now()
		  WHERE id = $1`, []any{uid, DeletedUserName, redacted}},
	}
	for _, s := range stmts {
		if _, err := tx.ExecContext(ctx, s.query, s.args...); err != nil {
			return err
		}
	}
	return nil
}
