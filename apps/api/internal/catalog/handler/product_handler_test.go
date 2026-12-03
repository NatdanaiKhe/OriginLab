package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/handler"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/usecase"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type mockProductRepo struct {
	createFn  func(ctx context.Context, p domain.CreateProductParams) (domain.Product, error)
	getByIDFn func(ctx context.Context, id uuid.UUID) (domain.Product, error)
	listFn    func(ctx context.Context, limit, offset int32) ([]domain.Product, error)
	updateFn  func(ctx context.Context, id uuid.UUID, p domain.UpdateProductParams) (domain.Product, error)
	deleteFn  func(ctx context.Context, id uuid.UUID) error
}

func (m *mockProductRepo) Create(ctx context.Context, p domain.CreateProductParams) (domain.Product, error) {
	if m.createFn != nil {
		return m.createFn(ctx, p)
	}
	return domain.Product{}, nil
}

func (m *mockProductRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return domain.Product{}, nil
}

func (m *mockProductRepo) List(ctx context.Context, limit, offset int32) ([]domain.Product, error) {
	if m.listFn != nil {
		return m.listFn(ctx, limit, offset)
	}
	return nil, nil
}

func (m *mockProductRepo) Update(ctx context.Context, id uuid.UUID, p domain.UpdateProductParams) (domain.Product, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, p)
	}
	return domain.Product{}, nil
}

func (m *mockProductRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func setupProductApp() (*fiber.App, *mockProductRepo) {
	repo := &mockProductRepo{}
	app := fiber.New()
	api := app.Group("/api/v1")
	handler.NewProductHandler(usecase.NewProductUseCase(repo)).RegisterRoutes(api)
	return app, repo
}

func TestProductHandler_List(t *testing.T) {
	t.Run("returns 200 with data array", func(t *testing.T) {
		app, repo := setupProductApp()
		id := uuid.New()
		repo.listFn = func(_ context.Context, _, _ int32) ([]domain.Product, error) {
			return []domain.Product{{
				ID:        id,
				Name:      "Arabica Blend",
				Price:     990,
				ImageUrl:  "https://cdn.originlab.com/arabica.png",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}}, nil
		}

		resp := doRequest(t, app, http.MethodGet, "/api/v1/products?limit=10&offset=0", "")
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
		if len(payload.Data) != 1 || payload.Data[0]["id"] != id.String() {
			t.Fatalf("unexpected payload: %+v", payload)
		}
	})

	t.Run("returns 500 on repo error", func(t *testing.T) {
		app, repo := setupProductApp()
		repo.listFn = func(_ context.Context, _, _ int32) ([]domain.Product, error) {
			return nil, errors.New("db down")
		}

		resp := doRequest(t, app, http.MethodGet, "/api/v1/products", "")
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("got status=%d, want=%d", resp.StatusCode, http.StatusInternalServerError)
		}
	})
}

func TestProductHandler_GetByID(t *testing.T) {
	validID := uuid.New()

	tests := []struct {
		name       string
		path       string
		repoErr    error
		wantStatus int
	}{
		{name: "returns 200 when found", path: "/api/v1/products/" + validID.String(), wantStatus: http.StatusOK},
		{name: "returns 400 on invalid UUID", path: "/api/v1/products/not-a-uuid", wantStatus: http.StatusBadRequest},
		{name: "returns 404 when not found", path: "/api/v1/products/" + validID.String(), repoErr: domain.ErrProductNotFound, wantStatus: http.StatusNotFound},
		{name: "returns 500 on unexpected error", path: "/api/v1/products/" + validID.String(), repoErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, repo := setupProductApp()
			repo.getByIDFn = func(_ context.Context, id uuid.UUID) (domain.Product, error) {
				if tc.repoErr != nil {
					return domain.Product{}, tc.repoErr
				}
				return domain.Product{ID: id, Name: "Arabica", Price: 990, ImageUrl: "https://cdn.originlab.com/a.png"}, nil
			}

			resp := doRequest(t, app, http.MethodGet, tc.path, "")
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status=%d, want=%d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}

func TestProductHandler_Create(t *testing.T) {
	validBody := `{"name":"Arabica","price":990,"stock_on_hand":5,"image_url":"https://cdn.originlab.com/a.png"}`

	tests := []struct {
		name       string
		body       string
		repoErr    error
		wantStatus int
	}{
		{name: "returns 201 on valid body", body: validBody, wantStatus: http.StatusCreated},
		{name: "returns 400 on invalid json", body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "returns 400 on validation error", body: `{"name":"   ","price":990,"image_url":"https://cdn.originlab.com/a.png"}`, wantStatus: http.StatusBadRequest},
		{name: "returns 400 on invalid category FK", body: validBody, repoErr: domain.ErrInvalidProductCategory, wantStatus: http.StatusBadRequest},
		{name: "returns 500 on unexpected error", body: validBody, repoErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, repo := setupProductApp()
			repo.createFn = func(_ context.Context, p domain.CreateProductParams) (domain.Product, error) {
				if tc.repoErr != nil {
					return domain.Product{}, tc.repoErr
				}
				return domain.Product{ID: uuid.New(), Name: p.Name, Price: p.Price, ImageUrl: p.ImageUrl}, nil
			}

			resp := doRequest(t, app, http.MethodPost, "/api/v1/products", tc.body)
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status=%d, want=%d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}

func TestProductHandler_Update(t *testing.T) {
	validID := uuid.New()
	validBody := `{"name":"Arabica Pro","price":1290,"stock_on_hand":10,"image_url":"https://cdn.originlab.com/a.png"}`

	tests := []struct {
		name       string
		path       string
		body       string
		repoErr    error
		wantStatus int
	}{
		{name: "returns 200 on success", path: "/api/v1/products/" + validID.String(), body: validBody, wantStatus: http.StatusOK},
		{name: "returns 400 on invalid UUID", path: "/api/v1/products/bad-uuid", body: validBody, wantStatus: http.StatusBadRequest},
		{name: "returns 400 on invalid json", path: "/api/v1/products/" + validID.String(), body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "returns 400 on validation error", path: "/api/v1/products/" + validID.String(), body: `{"name":"Arabica","price":0,"image_url":"https://cdn.originlab.com/a.png"}`, wantStatus: http.StatusBadRequest},
		{name: "returns 400 on invalid category FK", path: "/api/v1/products/" + validID.String(), body: validBody, repoErr: domain.ErrInvalidProductCategory, wantStatus: http.StatusBadRequest},
		{name: "returns 404 when not found", path: "/api/v1/products/" + validID.String(), body: validBody, repoErr: domain.ErrProductNotFound, wantStatus: http.StatusNotFound},
		{name: "returns 500 on unexpected error", path: "/api/v1/products/" + validID.String(), body: validBody, repoErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, repo := setupProductApp()
			repo.updateFn = func(_ context.Context, id uuid.UUID, p domain.UpdateProductParams) (domain.Product, error) {
				if tc.repoErr != nil {
					return domain.Product{}, tc.repoErr
				}
				return domain.Product{ID: id, Name: p.Name, Price: p.Price, ImageUrl: p.ImageUrl}, nil
			}

			resp := doRequest(t, app, http.MethodPut, tc.path, tc.body)
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("got status=%d, want=%d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}

func TestProductHandler_Delete(t *testing.T) {
	validID := uuid.New()

	tests := []struct {
		name       string
		path       string
		repoErr    error
		wantStatus int
	}{
		{name: "returns 204 on success", path: "/api/v1/products/" + validID.String(), wantStatus: http.StatusNoContent},
		{name: "returns 400 on invalid UUID", path: "/api/v1/products/bad-uuid", wantStatus: http.StatusBadRequest},
		{name: "returns 404 when not found", path: "/api/v1/products/" + validID.String(), repoErr: domain.ErrProductNotFound, wantStatus: http.StatusNotFound},
		{name: "returns 500 on unexpected error", path: "/api/v1/products/" + validID.String(), repoErr: errors.New("db down"), wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, repo := setupProductApp()
			repo.deleteFn = func(_ context.Context, _ uuid.UUID) error {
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
