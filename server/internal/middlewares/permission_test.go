package middlewares

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
)

func TestRequirePermission(t *testing.T) {
	cases := []struct {
		name   string
		access permission.Access
		want   int
	}{
		{"member", permission.Access{}, fiber.StatusForbidden},
		{"partial", permission.Access{Perms: permission.NewSet(permission.UsersView)}, fiber.StatusForbidden},
		{"granted", permission.Access{Perms: permission.NewSet(permission.UsersView, permission.UsersManage)}, fiber.StatusOK},
		{"superuser", permission.Access{IsSuperuser: true}, fiber.StatusOK},
	}
	m := &Middlewares{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := fiber.New(fiber.Config{ErrorHandler: func(c fiber.Ctx, err error) error {
				status, msg := apperr.From(err)
				return c.Status(status).SendString(msg)
			}})
			server.Get("/", func(c fiber.Ctx) error {
				tc.access.UserID = uuid.New()
				lib.ContextSetAccess(c, tc.access)
				return c.Next()
			}, m.RequirePermission(permission.UsersView, permission.UsersManage), func(c fiber.Ctx) error {
				return c.SendStatus(fiber.StatusOK)
			})

			res, err := server.Test(httptest.NewRequest("GET", "/", nil))
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tc.want {
				t.Errorf("status = %d, want %d", res.StatusCode, tc.want)
			}
		})
	}
}

func TestRequireAnyPermission(t *testing.T) {
	cases := []struct {
		name   string
		anyOf  []string
		access permission.Access
		want   int
	}{
		{"member", []string{permission.SettingsManage, permission.StorefrontPublish}, permission.Access{}, fiber.StatusForbidden},
		{"unrelated", []string{permission.SettingsManage, permission.StorefrontPublish}, permission.Access{Perms: permission.NewSet(permission.EventsView)}, fiber.StatusForbidden},
		{"first only", []string{permission.SettingsManage, permission.StorefrontPublish}, permission.Access{Perms: permission.NewSet(permission.SettingsManage)}, fiber.StatusOK},
		{"second only", []string{permission.SettingsManage, permission.StorefrontPublish}, permission.Access{Perms: permission.NewSet(permission.StorefrontPublish)}, fiber.StatusOK},
		{"both", []string{permission.SettingsManage, permission.StorefrontPublish}, permission.Access{Perms: permission.NewSet(permission.SettingsManage, permission.StorefrontPublish)}, fiber.StatusOK},
		{"superuser", []string{permission.SettingsManage, permission.StorefrontPublish}, permission.Access{IsSuperuser: true}, fiber.StatusOK},
		{"restricted key matching", []string{permission.SettingsManage, permission.StorefrontPublish}, (permission.Access{IsSuperuser: true}).Restrict([]string{permission.StorefrontPublish}), fiber.StatusOK},
		{"restricted key missing", []string{permission.SettingsManage, permission.StorefrontPublish}, (permission.Access{IsSuperuser: true}).Restrict([]string{permission.StorefrontEdit}), fiber.StatusForbidden},
		{"empty list denies", nil, permission.Access{IsSuperuser: true}, fiber.StatusForbidden},
	}
	m := &Middlewares{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := fiber.New(fiber.Config{ErrorHandler: func(c fiber.Ctx, err error) error {
				status, msg := apperr.From(err)
				return c.Status(status).SendString(msg)
			}})
			server.Get("/", func(c fiber.Ctx) error {
				tc.access.UserID = uuid.New()
				lib.ContextSetAccess(c, tc.access)
				return c.Next()
			}, m.RequireAnyPermission(tc.anyOf...), func(c fiber.Ctx) error {
				return c.SendStatus(fiber.StatusOK)
			})

			res, err := server.Test(httptest.NewRequest("GET", "/", nil))
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tc.want {
				t.Errorf("status = %d, want %d", res.StatusCode, tc.want)
			}
		})
	}
}
