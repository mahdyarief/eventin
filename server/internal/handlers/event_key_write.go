package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/siteimage"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

var errEventOutOfKeyReach = apperr.New(apperr.KindForbidden, "Acara tidak ditemukan atau di luar jangkauan pembuat kunci ini.")

// eventWrite returns what the repository must check and record when it writes
// e. A session gets no extra limit; an API key is audited, tied to the version
// it read and kept to drafts unless it may edit published events.
func eventWrite(c fiber.Ctx, e models.Event) (repositories.EventWrite, error) {
	if _, isKey := lib.ContextGetAPIKeyID(c); !isKey {
		return repositories.EventWrite{}, nil
	}
	access, meta, err := actor(c)
	if err != nil {
		return repositories.EventWrite{}, err
	}
	write := repositories.EventWrite{
		Audit:     &meta,
		DraftOnly: !access.Has(permission.EventsEditPublished),
		Version:   e.Version,
	}
	// A new event has no status yet. The repository checks again under its lock.
	if e.Status == "" {
		return write, nil
	}
	return write, write.CheckStatus(e.Status)
}

// requireVersion makes the write fail unless the event is still at the
// expected_version the caller sent, if any.
func requireVersion(c fiber.Ctx, write *repositories.EventWrite) error {
	var body struct {
		ExpectedVersion string `json:"expected_version"`
	}
	if err := readJSON(c, &body); err != nil {
		return err
	}
	if body.ExpectedVersion != "" {
		write.Version = body.ExpectedVersion
	}
	return nil
}

// keyReachError tells an API key that the event, not a missing scope, is why
// it was refused.
func keyReachError(c fiber.Ctx, err error) error {
	_, isKey := lib.ContextGetAPIKeyID(c)
	if isKey && errors.Is(err, apperr.ErrForbidden) {
		return errEventOutOfKeyReach
	}
	return err
}

// checkKeyPoster inspects an image sent with an API key. Panel uploads keep
// their own, looser rule.
func checkKeyPoster(c fiber.Ctx, raw []byte) error {
	if _, isKey := lib.ContextGetAPIKeyID(c); !isKey {
		return nil
	}
	return siteimage.CheckPoster(raw)
}
