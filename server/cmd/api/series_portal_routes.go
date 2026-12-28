package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/handlers"
	"eventin/internal/middlewares"
)

// registerSeriesPortalRoutes mounts Slice B public and member series endpoints.
// Integrate in server/cmd/api/routes.go inside routes() right after the existing
// /series SuperUser group:
//
//	registerSeriesPortalRoutes(v1, app, m)
func registerSeriesPortalRoutes(v1 fiber.Router, application *app.Application, m *middlewares.Middlewares) {
	publicSeries := handlers.NewPublicSeriesHandler(application)
	memberSeries := handlers.NewMemberSeriesHandler(application)

	// Public series routes (separate from SuperUser /series group).
	public := v1.Group("/public/series")
	public.Get("/:slug", publicSeries.Detail)
	public.Get("/:slug/materials/:material_id/open", publicSeries.OpenMaterial)

	// Verified-member series routes.
	me := v1.Group("/me/series", m.Authorization)
	me.Get("/", memberSeries.List)
	me.Get("/:id/people/:person_ref", memberSeries.Detail)
	me.Post("/:id/people/:person_ref/materials/:material_id/open", memberSeries.OpenMaterial)
	me.Get("/:id/people/:person_ref/certificates/:certificate_id/pdf", memberSeries.DownloadCertificatePDF)
}
