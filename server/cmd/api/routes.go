package main

import (
	"time"

	fiberadapter "github.com/Authula/authula/adapters/fiber"
	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/config"
	"eventin/internal/handlers"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

// Per-IP request budgets per minute: tight on the auth routes, loose on the
// rest of the API.
const (
	authRateLimit = 30
	apiRateLimit  = 120
	// eventWriteRateLimit is per API key, shared by every event write.
	eventWriteRateLimit = 20
)

func routes(r *fiber.App, app *app.Application, metrics *middlewares.RouteMetrics) {
	h := handlers.New(app)
	m := middlewares.New(app)

	r.Get("/health", h.Health.Check)

	// Authula: email & password, Google OAuth2 and magic-link sign-in,
	// plus GET /me and POST /sign-out, all under authBasePath. The limiter
	// guards password guessing and sign-in/reset email flooding.
	r.Use(authBasePath,
		middlewares.RateLimit(authRateLimit, app.Config.App.Env == config.EnvDevelopment, splitCSV(app.Config.App.RateLimitExemptIPs)),
		fiberadapter.New(fiberadapter.Config{Handler: app.Auth.Handler()}),
	)

	exemptLoopback := app.Config.App.Env == config.EnvDevelopment
	exemptIPs := splitCSV(app.Config.App.RateLimitExemptIPs)

	// ponytail: the limiters count in memory, so each replica has its own
	// budget; give them shared storage once there is more than one instance.
	r.Get("/api/v1/events/:id/checkins/search", m.Authorization, middlewares.ScanRateLimit(), h.Event.CheckInSearch)
	r.Get("/api/v1/events/:id/checkins/logs", m.Authorization, h.Event.ScanLogs)
	r.Get("/api/v1/events/:id/checkins/audit", m.Authorization, h.Event.CheckInAuditLogs)
	r.Post("/api/v1/events/:id/checkins/checkout", m.Authorization, middlewares.ScanRateLimit(), h.Event.CheckOut)
	r.Post("/api/v1/events/:id/checkins", m.Authorization, middlewares.ScanRateLimit(), h.Event.CheckIn)
	r.Post("/api/v1/events/:id/consumption/redeem", m.Authorization, middlewares.ScanRateLimit(), h.Event.RedeemMeal)
	v1 := r.Group("/api/v1", middlewares.RateLimit(apiRateLimit, exemptLoopback, exemptIPs))

	// Reads are public; writes need a signed-in user holding the route's
	// permission (RequirePermission) or, under /events/:id, the per-event
	// check in the handler (authorizeEvent). Idempotency comes
	// last, after the caller is known, and replays a repeated write instead of
	// applying it twice (see middlewares.Idempotency). One guard serves every
	// write route: its keys are already scoped per route, and a shared cache
	// means a single in-memory store instead of one per route.
	idempotent := middlewares.Idempotency()
	publicIdempotent := middlewares.PublicIdempotency()

	// The application profile: Authula knows the user, eventin knows the role.
	v1.Get("/member-options", h.Me.Options)
	v1.Get("/me", m.Authorization, h.Me.Get)
	v1.Get("/me/tickets", m.Authorization, h.Event.MemberTickets)
	v1.Post("/me/tickets/:slug/replace", m.Authorization, h.Event.MemberReplace)

	v1.Get("/internal/metrics", m.Authorization, m.RequirePermission(permission.SettingsManage), metrics.Handler())
	v1.Get("/whatsapp-template", h.WhatsAppTemplate.GetDefault)
	v1.Put("/whatsapp-template", m.Authorization, m.RequirePermission(permission.CommsTemplates), idempotent, h.WhatsAppTemplate.SaveDefault)
	v1.Get("/email-template", m.Authorization, m.RequirePermission(permission.CommsTemplates), h.EmailTemplate.GetDefault)
	v1.Put("/email-template", m.Authorization, m.RequirePermission(permission.CommsTemplates), idempotent, h.EmailTemplate.SaveDefault)
	v1.Post("/email-template/preview", m.Authorization, m.RequirePermission(permission.CommsTemplates), h.EmailTemplate.Preview)
	v1.Get("/email-jobs", m.Authorization, m.RequirePermission(permission.CommsSend), h.EmailJob.List)
	v1.Get("/email-jobs/history", m.Authorization, h.EmailJob.History)
	v1.Post("/email-jobs/:jobId/retry", m.Authorization, m.RequirePermission(permission.CommsSend), idempotent, h.EmailJob.Retry)
	v1.Get("/media/events/:filename", h.Event.ServeBanner)

	v1.Get("/installation", m.AuthorizationOrKey(), h.Installation.Get)
	v1.Get("/manage/events", m.AuthorizationOrKey(permission.EventsView), h.Event.Manage)
	v1.Get("/attendees", m.Authorization, h.Event.AttendeeDirectory)
	v1.Get("/attendees/history", m.Authorization, h.Event.AttendeeHistory)
	events := v1.Group("/events")
	events.Get("/", h.Event.List)
	events.Get("/:slug", h.Event.Detail)
	events.Post("/:slug/views", middlewares.PageViewRateLimit(exemptLoopback, exemptIPs), h.Event.RecordPageView)
	// Event content also takes API keys; the handler keeps a key away from the
	// event status and, without events.edit_published, from anything but drafts.
	eventWriteLimit := middlewares.APIKeyRateLimit(eventWriteRateLimit, time.Minute)
	events.Post("/", m.AuthorizationOrKey(permission.EventsEdit), m.RequirePermission(permission.EventsCreate), eventWriteLimit, idempotent, h.Event.Save)
	events.Patch("/:id", m.AuthorizationOrKey(permission.EventsEdit), eventWriteLimit, idempotent, h.Event.Save)
	events.Post("/:id/banner", m.AuthorizationOrKey(permission.EventsEdit), eventWriteLimit, h.Event.UploadBanner)
	events.Delete("/:id/banner", m.AuthorizationOrKey(permission.EventsEdit), eventWriteLimit, h.Event.DeleteBanner)
	events.Post("/:id/cancel", m.Authorization, idempotent, h.Event.Cancel)
	events.Post("/:id/archive", m.Authorization, idempotent, h.Event.Archive)
	events.Post("/:id/duplicate", m.Authorization, idempotent, h.Event.Duplicate)
	events.Post("/:id/recurrences", m.Authorization, idempotent, h.Event.CreateRecurrences)
	events.Delete("/:id", m.Authorization, idempotent, h.Event.Delete)
	events.Get("/:id/staff", m.Authorization, h.Event.ListStaff)
	events.Put("/:id/staff", m.Authorization, idempotent, h.Event.Staff)
	events.Get("/:id/volunteers", m.Authorization, h.Event.ListVolunteers)
	events.Post("/:id/volunteers", m.Authorization, idempotent, h.Event.CreateVolunteer)
	events.Patch("/:id/volunteers/:volunteerId", m.Authorization, idempotent, h.Event.UpdateVolunteer)
	events.Delete("/:id/volunteers/:volunteerId", m.Authorization, idempotent, h.Event.DeleteVolunteer)
	events.Get("/:id/volunteer-shifts", m.Authorization, h.Event.ListVolunteerShifts)
	events.Post("/:id/volunteer-shifts", m.Authorization, idempotent, h.Event.CreateVolunteerShift)
	events.Patch("/:id/volunteer-shifts/:shiftId", m.Authorization, idempotent, h.Event.UpdateVolunteerShift)
	events.Delete("/:id/volunteer-shifts/:shiftId", m.Authorization, idempotent, h.Event.DeleteVolunteerShift)
	events.Get("/:id/summary", m.AuthorizationOrKey(permission.EventsView), h.Event.Summary)
	events.Get("/:id/reports", m.Authorization, h.Event.Reports)
	events.Get("/:id/monitor", m.Authorization, h.Event.Monitor)
	events.Get("/:id/consumption", m.Authorization, h.Event.Consumption)
	events.Get("/:id/consumption/redemptions", m.Authorization, h.Event.MealRedemptions)
	events.Get("/:id/sessions", m.Authorization, h.Event.Sessions)
	events.Put("/:id/sessions", m.Authorization, idempotent, h.Event.ReplaceSessions)
	events.Post("/:id/sessions", m.Authorization, idempotent, h.Event.CreateSession)
	events.Patch("/:id/sessions/:sessionId", m.Authorization, idempotent, h.Event.UpdateSession)
	events.Delete("/:id/sessions/:sessionId", m.Authorization, idempotent, h.Event.DeleteSession)
	events.Get("/:id/materials", m.Authorization, h.Event.ListMaterials)
	events.Post("/:id/materials", m.Authorization, h.Event.CreateMaterial)
	events.Patch("/:id/materials/:materialId", m.Authorization, h.Event.UpdateMaterial)
	events.Delete("/:id/materials/:materialId", m.Authorization, h.Event.DeleteMaterial)
	events.Get("/:id/materials/:materialId/file", m.Authorization, h.Event.DownloadAdminMaterialFile)
	events.Get("/:id/form-fields", m.Authorization, h.Event.FormFields)
	events.Put("/:id/form-fields", m.Authorization, idempotent, h.Event.ReplaceFormFields)
	events.Get("/:id/attendees", m.Authorization, h.Event.Attendees)
	events.Post("/:id/attendees", m.Authorization, idempotent, h.Event.AddAttendee)
	events.Post("/:id/attendees/bulk", m.Authorization, idempotent, h.Event.BulkAttendees)
	events.Post("/:id/attendees/import/preview", m.Authorization, h.Event.PreviewAttendeeImport)
	events.Post("/:id/attendees/import", m.Authorization, idempotent, h.Event.CommitAttendeeImport)
	events.Patch("/:id/attendees/:registrationId", m.Authorization, idempotent, h.Event.UpdateAttendee)
	events.Post("/:id/attendees/:registrationId/checkin-correction", m.Authorization, idempotent, h.Event.CorrectCheckIn)
	events.Post("/:id/attendees/:registrationId/revoke", m.Authorization, idempotent, h.Event.RevokeAttendee)
	events.Post("/:id/attendees/:registrationId/resend", m.Authorization, idempotent, h.Event.ResendAttendeeTicket)
	events.Get("/:id/attendees/:registrationId/ticket.pdf", m.Authorization, h.Event.DownloadAttendeeTicketPDF)
	events.Get("/:id/attendees/:registrationId/badge.pdf", m.Authorization, h.Event.DownloadAttendeeBadgePDF)
	events.Post("/:id/attendees/:registrationId/approve", m.Authorization, idempotent, h.Event.ApproveRegistration)
	events.Post("/:id/attendees/:registrationId/reject", m.Authorization, idempotent, h.Event.RejectRegistration)
	events.Get("/:id/invites", m.Authorization, h.Event.ListInvites)
	events.Post("/:id/invites", m.Authorization, idempotent, h.Event.CreateInvite)
	events.Post("/:id/invites/:inviteId/revoke", m.Authorization, idempotent, h.Event.RevokeInvite)
	events.Get("/:id/attendees.csv", m.Authorization, h.Event.Export)
	events.Get("/:id/attendees.xlsx", m.Authorization, h.Event.ExportXLSX)
	events.Get("/:id/tickets.pdf", m.Authorization, h.Event.ExportTicketsPDF)
	events.Get("/:id/tickets-qr.zip", m.Authorization, h.Event.ExportTicketsQRZip)
	events.Get("/:id/badges.pdf", m.Authorization, h.Event.ExportBadgesPDF)
	events.Get("/:id/waitlist", m.Authorization, h.Event.ListWaitlist)
	events.Post("/:id/waitlist/advance", m.Authorization, idempotent, h.Event.AdvanceWaitlist)
	events.Get("/:id/whatsapp-template", m.Authorization, h.Event.GetWhatsAppTemplate)
	events.Put("/:id/whatsapp-template", m.Authorization, idempotent, h.Event.SaveWhatsAppTemplate)
	events.Get("/:id/email-template", m.Authorization, h.Event.GetEmailTemplate)
	events.Put("/:id/email-template", m.Authorization, idempotent, h.Event.SaveEmailTemplate)
	events.Get("/:id/email-jobs", m.Authorization, h.Event.ListEmailJobs)
	events.Post("/:id/email-jobs/:jobId/retry", m.Authorization, idempotent, h.Event.RetryEmailJob)
	events.Get("/:id/reminders", m.Authorization, h.Event.GetReminders)
	events.Post("/:id/reminders/sync", m.Authorization, idempotent, h.Event.SyncReminders)
	events.Post("/:id/announcements", m.Authorization, idempotent, h.Event.SendAnnouncement)
	events.Post("/:slug/registrations", publicIdempotent, h.Event.Register)
	events.Post("/:slug/family-registrations", publicIdempotent, h.Event.RegisterFamily)
	events.Post("/:slug/invite-preview", h.Event.PreviewInvite)
	events.Post("/:slug/waitlist", h.Event.JoinWaitlist)
	events.Post("/:slug/waitlist/preview", h.Event.PreviewWaitlistOffer)
	events.Post("/:slug/waitlist/claim", h.Event.ClaimWaitlistOffer)
	events.Post("/:slug/ticket-requests", middlewares.TicketRecoveryRateLimit(exemptLoopback, exemptIPs), h.Event.RequestRecovery)
	events.Post("/:slug/ticket-replacements", h.Event.Replace)
	events.Post("/:slug/ticket-preview", h.Event.TicketPreview)
	events.Post("/:slug/ticket-pdf", h.Event.DownloadTicketPDF)
	events.Post("/:slug/ticket-rsvp", h.Event.UpdateTicketRSVP)
	events.Post("/:slug/ticket-cancel", h.Event.CancelTicket)
	events.Post("/:slug/materials", h.Event.ListPublicMaterials)
	events.Post("/:slug/materials/:materialId/file", h.Event.DownloadPublicMaterialFile)

	// Master data reads stay public; changes need master.manage.
	masterManage := m.RequirePermission(permission.MasterManage)
	categories := v1.Group("/categories")
	categories.Get("/", h.Category.List)
	categories.Get("/:id", h.Category.Get)
	categories.Post("/", m.Authorization, masterManage, idempotent, h.Category.Create)
	categories.Put("/:id", m.Authorization, masterManage, idempotent, h.Category.Update)
	categories.Delete("/:id", m.Authorization, masterManage, idempotent, h.Category.Delete)
	categories.Put("/:id/restore", m.Authorization, masterManage, idempotent, h.Category.Restore)
	categories.Delete("/:id/force", m.Authorization, masterManage, idempotent, h.Category.DeletePermanently)

	speakers := v1.Group("/speakers")
	speakers.Get("/", h.Speaker.List)
	speakers.Get("/:id", h.Speaker.Get)
	speakers.Post("/", m.Authorization, masterManage, idempotent, h.Speaker.Create)
	speakers.Put("/:id", m.Authorization, masterManage, idempotent, h.Speaker.Update)
	speakers.Delete("/:id", m.Authorization, masterManage, idempotent, h.Speaker.Delete)
	speakers.Put("/:id/restore", m.Authorization, masterManage, idempotent, h.Speaker.Restore)
	speakers.Delete("/:id/force", m.Authorization, masterManage, idempotent, h.Speaker.DeletePermanently)

	locations := v1.Group("/locations")
	locations.Get("/", h.Location.List)
	locations.Get("/:id", h.Location.Get)
	locations.Post("/", m.Authorization, masterManage, idempotent, h.Location.Create)
	locations.Put("/:id", m.Authorization, masterManage, idempotent, h.Location.Update)
	locations.Delete("/:id", m.Authorization, masterManage, idempotent, h.Location.Delete)
	locations.Put("/:id/restore", m.Authorization, masterManage, idempotent, h.Location.Restore)
	locations.Delete("/:id/force", m.Authorization, masterManage, idempotent, h.Location.DeletePermanently)

	series := v1.Group("/series", m.Authorization, m.RequirePermission(permission.SeriesManage))
	series.Get("/", h.Series.List)
	series.Get("/event-links", h.Series.ListEventLinks)
	series.Get("/:id", h.Series.Get)
	series.Post("/", idempotent, h.Series.Create)
	series.Put("/:id", idempotent, h.Series.Update)
	series.Delete("/:id", idempotent, h.Series.Delete)
	series.Put("/:id/events", idempotent, h.Series.SetEvents)
	series.Patch("/:id/events/:event_id/completion", idempotent, h.Series.SetEventCompletion)
	series.Get("/:id/matrix", h.Series.Matrix)
	series.Get("/:id/materials", h.Series.ListMaterials)
	series.Post("/:id/recurrences/preview", h.Series.PreviewRecurrences)
	series.Post("/:id/recurrences", idempotent, h.Series.CreateRecurrences)
	series.Get("/:id/attendance", h.Series.Attendance)
	series.Get("/:id/certificates", h.Series.ListCertificates)
	series.Post("/:id/certificates/issue", m.RequirePermission(permission.SeriesCertIssue), idempotent, h.Series.IssueCertificates)
	series.Get("/:id/certificates/:certificateId/pdf", h.Series.DownloadCertificatePDF)

	registerOrganizerRoutes(v1, h, m)
	registerSeriesPortalRoutes(v1, app, m)
	registerAdminAccessRoutes(v1, h, m)
	registerPrivacyRoutes(v1, h, m)
	registerOfflineRoutes(v1, h, m)
	registerTicketTransferRoutes(v1, h, m)
	registerTotpCheckinRoutes(v1, h, m)
	registerIntegrationRoutes(v1, h, m)
	// Register preview before storefront's auth-scoped group so public POST /storefront/preview stays reachable.
	registerStorefrontPreviewRoutes(v1, h, m)
	registerStorefrontRoutes(v1, h, m)
	registerMCPRoutes(r, app, m)
}
