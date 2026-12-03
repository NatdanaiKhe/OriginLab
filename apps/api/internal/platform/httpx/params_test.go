package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/platform/httpx"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func TestParseUUIDParam(t *testing.T) {
	validID := uuid.New()

	tests := []struct {
		name       string
		path       string
		route      string
		wantStatus int
	}{
		{
			name:       "parses valid UUID",
			route:      "/items/:id",
			path:       "/items/" + validID.String(),
			wantStatus: http.StatusOK,
		},
		{
			name:       "rejects invalid UUID",
			route:      "/items/:id",
			path:       "/items/not-a-uuid",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "rejects missing id param",
			route:      "/items",
			path:       "/items",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			app.Get(tc.route, func(c fiber.Ctx) error {
				id, err := httpx.ParseUUIDParam(c)
				if err != nil {
					return c.SendStatus(http.StatusBadRequest)
				}
				if id != validID {
					t.Fatalf("got id=%v, want=%v", id, validID)
				}
				return c.SendStatus(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status=%d, want=%d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}
