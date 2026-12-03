package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/handler"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/usecase"
	"github.com/gofiber/fiber/v3"
)

type mockCategoryRepo struct {
	createFn  func(ctx context.Context, name, description string) (domain.Category, error)
	getByIDFn func(ctx context.Context, id int32) (domain.Category, error)
	listFn    func(ctx context.Context, limit, offset int32) ([]domain.Category, error)
	updateFn  func(ctx context.Context, id int32, name, description string) error
	deleteFn  func(ctx context.Context, id int32) error
}

func (m *mockCategoryRepo) Create(ctx context.Context, name, description string) (domain.Category, error) {
	if m.createFn != nil {
		return m.createFn(ctx, name, description)
	}
	return domain.Category{}, nil
}

func (m *mockCategoryRepo) GetByID(ctx context.Context, id int32) (domain.Category, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return domain.Category{}, nil
}

func (m *mockCategoryRepo) List(ctx context.Context, limit, offset int32) ([]domain.Category, error) {
	if m.listFn != nil {
		return m.listFn(ctx, limit, offset)
	}
	return nil, nil
}

func (m *mockCategoryRepo) Update(ctx context.Context, id int32, name, description string) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, name, description)
	}
	return nil
}

func (m *mockCategoryRepo) Delete(ctx context.Context, id int32) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func doRequest(t *testing.T, app *fiber.App, method, target, body string) *http.Response {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	return resp
}

func setupCategoryApp() (*fiber.App, *mockCategoryRepo) {
	repo := &mockCategoryRepo{}
	app := fiber.New()
	api := app.Group("/api/v1")
	handler.NewCategoryHandler(usecase.NewCategoryUseCase(repo)).RegisterRoutes(api)
	return app, repo
}

func TestCategoryHandler_List(t *testing.T) {
	t.Run("returns 200 with data array", func(t *testing.T) {
		app, repo := setupCategoryApp()
		repo.listFn = func(_ context.Context, _, _ int32) ([]domain.Category, error) {
			return []domain.Category{{ID: 1, Name: "Coffee", CreatedAt: time.Now(), UpdatedAt: time.Now()}}, nil
		}

		resp := doRequest(t, app, http.MethodGet, "/api/v1/categories?limit=10&offset=0", "")
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("got status=%d, want=%d", resp.StatusCode, http.StatusOK)
		}
		var payload struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if len(payload.Data) != 1 || payload.Data[0]["name"] != "Coffee" {
			t.Fatalf("unexpected payload: %+v", payload)
		}
	})

	t.Run("returns 500 on repo error", func(t *testing.T) {
		app, repo := setupCategoryApp()
		repo.listFn = func(_ context.Context, _, _ int32) ([]domain.Category, error) {
			return nil, errors.New("db down")
		}

		resp := doRequest(t, app, http.MethodGet, "/api/v1/categories", "")
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("got status=%d, want=%d", resp.StatusCode, http.StatusInternalServerError)
		}
	})
}

func TestCategoryHandler_GetByID(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		repoErr    error
		wantStatus int
	}{
		{name: "returns 200 when found", path: "/api/v1/categories/1", wantStatus: http.StatusOK},
		{name: "returns 400 on invalid id", path: "/api/v1/categories/abc", wantStatus: http.StatusBadRequest},
		{name: "returns 404 when not found", path: "/api/v1/categories/99", repoErr: domain.ErrCategoryNotFound, wantStatus: http.StatusNotFound},
		{name: "returns 500 on unexpected error", path: "/api/v1/categories/1", repoErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, repo := setupCategoryApp()
			repo.getByIDFn = func(_ context.Context, id int32) (domain.Category, error) {
				if tc.repoErr != nil {
					return domain.Category{}, tc.repoErr
				}
				return domain.Category{ID: id, Name: "Coffee"}, nil
			}

			resp := doRequest(t, app, http.MethodGet, tc.path, "")
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status=%d, want=%d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}

func TestCategoryHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		repoErr    error
		wantStatus int
	}{
		{name: "returns 201 on valid body", body: `{"name":"Coffee","description":"Beans"}`, wantStatus: http.StatusCreated},
		{name: "returns 400 on invalid json", body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "returns 400 on empty name", body: `{"name":"   "}`, wantStatus: http.StatusBadRequest},
		{name: "returns 500 on repo error", body: `{"name":"Coffee"}`, repoErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, repo := setupCategoryApp()
			repo.createFn = func(_ context.Context, name, desc string) (domain.Category, error) {
				if tc.repoErr != nil {
					return domain.Category{}, tc.repoErr
				}
				return domain.Category{ID: 1, Name: name, Description: desc}, nil
			}

			resp := doRequest(t, app, http.MethodPost, "/api/v1/categories", tc.body)
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status=%d, want=%d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}

func TestCategoryHandler_Update(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		repoErr    error
		wantStatus int
	}{
		{name: "returns 204 on success", path: "/api/v1/categories/1", body: `{"name":"Tea"}`, wantStatus: http.StatusNoContent},
		{name: "returns 400 on invalid id", path: "/api/v1/categories/abc", body: `{"name":"Tea"}`, wantStatus: http.StatusBadRequest},
		{name: "returns 400 on invalid json", path: "/api/v1/categories/1", body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "returns 400 on blank name", path: "/api/v1/categories/1", body: `{"name":"  "}`, wantStatus: http.StatusBadRequest},
		{name: "returns 404 when not found", path: "/api/v1/categories/99", body: `{"name":"Tea"}`, repoErr: domain.ErrCategoryNotFound, wantStatus: http.StatusNotFound},
		{name: "returns 500 on unexpected error", path: "/api/v1/categories/1", body: `{"name":"Tea"}`, repoErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, repo := setupCategoryApp()
			repo.updateFn = func(_ context.Context, _ int32, _, _ string) error {
				return tc.repoErr
			}

			resp := doRequest(t, app, http.MethodPut, tc.path, tc.body)
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status=%d, want=%d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}

func TestCategoryHandler_Delete(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		repoErr    error
		wantStatus int
	}{
		{name: "returns 204 on success", path: "/api/v1/categories/1", wantStatus: http.StatusNoContent},
		{name: "returns 400 on invalid id", path: "/api/v1/categories/abc", wantStatus: http.StatusBadRequest},
		{name: "returns 404 when not found", path: "/api/v1/categories/99", repoErr: domain.ErrCategoryNotFound, wantStatus: http.StatusNotFound},
		{name: "returns 500 on unexpected error", path: "/api/v1/categories/1", repoErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, repo := setupCategoryApp()
			repo.deleteFn = func(_ context.Context, _ int32) error {
				return tc.repoErr
			}

			resp := doRequest(t, app, http.MethodDelete, tc.path, "")
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status=%d, want=%d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}
