package main

import "eventin/internal/lib/permission"

// signedInOnly lists the routes that need only a signed-in user, each with
// where its access is actually scoped. Anything else behind m.Authorization
// must use m.RequirePermission or call authorizeEvent in its handler.
var signedInOnly = map[string]string{
	"ALL /mcp":                                     "requires a valid API key via RequireAPIKey; each tool checks its own REST route permission",
	"GET /api/v1/installation":                     "any signed-in user or valid API key may read installation info and its own effective scopes",
	"GET /api/v1/me":                               "the caller's own profile",
	"GET /api/v1/me/tickets":                       "the caller's own tickets",
	"POST /api/v1/me/tickets/:slug/replace":        "the caller's own tickets",
	"POST /api/v1/me/tickets/:slug/transfer":       "the caller's own tickets (MemberRegistrationID by verified email)",
	"GET /api/v1/me/tickets/:slug/totp":            "the caller's own tickets",
	"GET /api/v1/me/series":                        "the caller's own series",
	"GET /api/v1/me/series/:id/people/:person_ref": "the caller's own series",
	"POST /api/v1/me/series/:id/people/:person_ref/materials/:material_id/open":     "the caller's own series",
	"GET /api/v1/me/series/:id/people/:person_ref/certificates/:certificate_id/pdf": "the caller's own series",
	"POST /api/v1/me/delete-account":                                                "the caller's own account",
	"GET /api/v1/manage/events":                                                     "the repository keeps events the caller staffs unless global events.view",
	"GET /api/v1/attendees":                                                         "requireDirectoryAccess: managers or global attendees.view",
	"GET /api/v1/attendees/history":                                                 "requireDirectoryAccess: managers or global attendees.view",
	"GET /api/v1/email-jobs/history":                                                "managers or global reports.view; per-event filter uses authorizeEventIn",
	"GET /api/v1/events/:id/checkins/search":                                        "event_staff or global check-in (globalCheckinRole)",
	"POST /api/v1/events/:id/checkins":                                              "loadStaffAccessTx: event_staff or global check-in role",
	"POST /api/v1/events/:id/checkins/checkout":                                     "loadStaffAccessTx: event_staff or global check-in role",
	"POST /api/v1/events/:id/consumption/redeem":                                    "loadStaffAccessTx: event_staff or global check-in role",
}

// apiKeyRoutes lists every route that accepts X-API-Key via AuthorizationOrKey
// or RequireAPIKey, mapped to its canonical sorted comma-separated scope list
// ("" when any valid key is accepted).
var apiKeyRoutes = map[string]string{
	"ALL /mcp":                                          "",
	"GET /api/v1/installation":                          "",
	"GET /api/v1/manage/events":                         permission.EventsView,
	"GET /api/v1/events/:id/summary":                    permission.EventsView,
	"POST /api/v1/events":                               permission.EventsEdit,
	"PATCH /api/v1/events/:id":                          permission.EventsEdit,
	"POST /api/v1/events/:id/banner":                    permission.EventsEdit,
	"DELETE /api/v1/events/:id/banner":                  permission.EventsEdit,
	"GET /api/v1/storefront":                            permission.StorefrontEdit,
	"PATCH /api/v1/storefront/draft":                    permission.StorefrontEdit,
	"DELETE /api/v1/storefront/draft":                   permission.StorefrontEdit,
	"POST /api/v1/storefront/publish":                   permission.StorefrontPublish,
	"POST /api/v1/storefront/rollback":                  permission.StorefrontPublish,
	"GET /api/v1/storefront/revisions":                  permission.StorefrontEdit,
	"GET /api/v1/storefront/export":                     permission.StorefrontEdit,
	"POST /api/v1/storefront/import":                    permission.StorefrontEdit,
	"POST /api/v1/storefront/revisions/:number/preview": permission.StorefrontEdit,
	"PUT /api/v1/organizer":                             permission.StorefrontPublish,
	"POST /api/v1/organizer/logo":                       permission.StorefrontPublish,
	"DELETE /api/v1/organizer/logo":                     permission.StorefrontPublish,
	"POST /api/v1/organizer/icon":                       permission.StorefrontPublish,
	"DELETE /api/v1/organizer/icon":                     permission.StorefrontPublish,
	"POST /api/v1/organizer/hero":                       permission.StorefrontPublish,
	"PUT /api/v1/organizer/hero":                        permission.StorefrontPublish,
	"DELETE /api/v1/organizer/hero":                     permission.StorefrontPublish,
}

// publicRoutes lists every route intentionally registered without
// Authorization, AuthorizationOrKey, or RequireAPIKey.
var publicRoutes = map[string]string{
	"GET /health":                                                 "liveness probe",
	"GET /api/v1/member-options":                                  "public registration options",
	"GET /api/v1/organizer":                                       "public site identity",
	"GET /api/v1/media/site/:filename":                            "public site logo and icon media",
	"GET /api/v1/whatsapp-template":                               "public default template for event preview",
	"GET /api/v1/media/events/:filename":                          "public event banner media",
	"GET /api/v1/events":                                          "public event listing",
	"GET /api/v1/events/:slug":                                    "public event detail",
	"POST /api/v1/events/:slug/views":                             "public page view counter (rate-limited)",
	"POST /api/v1/events/:slug/registrations":                     "public event registration",
	"POST /api/v1/events/:slug/family-registrations":              "public family registration",
	"POST /api/v1/events/:slug/invite-preview":                    "invite-token gated preview",
	"POST /api/v1/events/:slug/waitlist":                          "public waitlist join",
	"POST /api/v1/events/:slug/waitlist/preview":                  "waitlist-token gated preview",
	"POST /api/v1/events/:slug/waitlist/claim":                    "waitlist-token gated claim",
	"POST /api/v1/events/:slug/ticket-requests":                   "public ticket recovery (rate-limited)",
	"POST /api/v1/events/:slug/ticket-replacements":               "ticket-token gated replacement",
	"POST /api/v1/events/:slug/ticket-preview":                    "ticket-token gated preview",
	"POST /api/v1/events/:slug/ticket-pdf":                        "ticket-token gated PDF download",
	"POST /api/v1/events/:slug/ticket-rsvp":                       "ticket-token gated RSVP",
	"POST /api/v1/events/:slug/ticket-cancel":                     "ticket-token gated cancellation",
	"POST /api/v1/events/:slug/materials":                         "ticket-token gated event materials list",
	"POST /api/v1/events/:slug/materials/:materialId/file":        "ticket-token gated material file",
	"GET /api/v1/categories":                                      "public master data read",
	"GET /api/v1/categories/:id":                                  "public master data read",
	"GET /api/v1/speakers":                                        "public master data read",
	"GET /api/v1/speakers/:id":                                    "public master data read",
	"GET /api/v1/locations":                                       "public master data read",
	"GET /api/v1/locations/:id":                                   "public master data read",
	"GET /api/v1/public/series/:slug":                             "public series portal detail",
	"GET /api/v1/public/series/:slug/materials/:material_id/open": "public series material open",
	"POST /api/v1/public/checkin-links/:token/scan":               "check-in link token authorized scan",
	"POST /api/v1/storefront/preview":                             "signed preview token authorized read (CSS, SEO, revision, state only)",
}
