package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/usecase"
	"github.com/google/uuid"
)

type mockProductRepo struct {
	createFn  func(ctx context.Context, p domain.CreateProductParams) (domain.Product, error)
	listFn    func(ctx context.Context, limit, offset int32) ([]domain.Product, error)
	getByIDFn func(ctx context.Context, id uuid.UUID) (domain.Product, error)
	updateFn  func(ctx context.Context, id uuid.UUID, p domain.UpdateProductParams) (domain.Product, error)
	deleteFn  func(ctx context.Context, id uuid.UUID) error
}

func (m *mockProductRepo) Create(ctx context.Context, p domain.CreateProductParams) (domain.Product, error) {
	if m.createFn != nil {
		return m.createFn(ctx, p)
	}
	return domain.Product{}, nil
}

func (m *mockProductRepo) List(ctx context.Context, limit, offset int32) ([]domain.Product, error) {
	if m.listFn != nil {
		return m.listFn(ctx, limit, offset)
	}
	return nil, nil
}

func (m *mockProductRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return domain.Product{}, nil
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

func setupProductTest() (*usecase.ProductUseCase, *mockProductRepo) {
	repo := &mockProductRepo{}
	return usecase.NewProductUseCase(repo), repo
}

func TestProductUseCase_Create(t *testing.T) {
	tests := []struct {
		name     string
		input    domain.CreateProductParams
		wantErr  error
		wantName string
	}{
		{
			name: "creates product successfully",
			input: domain.CreateProductParams{
				Name:     "Arabica Blend",
				Price:    990,
				ImageUrl: "https://cdn.originlab.com/arabica-blend.png",
			},
			wantName: "Arabica Blend",
		},
		{
			name: "trims whitespace and creates product",
			input: domain.CreateProductParams{
				Name:     "  Arabica Blend  ",
				Price:    990,
				ImageUrl: " https://cdn.originlab.com/arabica-blend.png ",
			},
			wantName: "Arabica Blend",
		},
		{
			name:    "rejects whitespace-only name",
			input:   domain.CreateProductParams{Name: "   ", Price: 990, ImageUrl: "https://cdn.originlab.com/arabica-blend.png"},
			wantErr: domain.ErrInvalidProductName,
		},
		{
			name:    "rejects non-positive price",
			input:   domain.CreateProductParams{Name: "Arabica Blend", Price: 0, ImageUrl: "https://cdn.originlab.com/arabica-blend.png"},
			wantErr: domain.ErrInvalidProductPrice,
		},
		{
			name:    "rejects negative price",
			input:   domain.CreateProductParams{Name: "Arabica Blend", Price: -100, ImageUrl: "https://cdn.originlab.com/arabica-blend.png"},
			wantErr: domain.ErrInvalidProductPrice,
		},
		{
			name:    "rejects negative stock",
			input:   domain.CreateProductParams{Name: "Arabica Blend", Price: 990, StockOnHand: -5, ImageUrl: "https://cdn.originlab.com/arabica-blend.png"},
			wantErr: domain.ErrInvalidProductStock,
		},
		{
			name:    "rejects empty image URL",
			input:   domain.CreateProductParams{Name: "Arabica Blend", Price: 990, ImageUrl: ""},
			wantErr: domain.ErrInvalidProductImageUrl,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repoCalled := false
			uc, repo := setupProductTest()
			repo.createFn = func(_ context.Context, p domain.CreateProductParams) (domain.Product, error) {
				repoCalled = true
				return domain.Product{ID: uuid.New(), Name: p.Name, Price: p.Price}, nil
			}

			got, err := uc.Create(context.Background(), tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
			if tc.wantErr != nil && repoCalled {
				t.Fatal("expected repo not to be called on validation error")
			}
			if tc.wantErr == nil && got.Name != tc.wantName {
				t.Fatalf("got name=%q, want=%q", got.Name, tc.wantName)
			}
		})
	}
}

func TestProductUseCase_List(t *testing.T) {
	repoErr := errors.New("db error")

	tests := []struct {
		name       string
		limit      int32
		offset     int32
		repoItems  []domain.Product
		repoErr    error
		wantLimit  int32
		wantOffset int32
		wantLen    int
		wantErr    error
	}{
		{
			name:       "returns products with valid pagination",
			limit:      10,
			offset:     5,
			repoItems:  []domain.Product{{Name: "Arabica"}, {Name: "Robusta"}},
			wantLimit:  10,
			wantOffset: 5,
			wantLen:    2,
		},
		{
			name:       "clamps negative limit and offset",
			limit:      -1,
			offset:     -5,
			repoItems:  []domain.Product{},
			wantLimit:  20,
			wantOffset: 0,
		},
		{
			name:       "clamps limit over 100",
			limit:      150,
			offset:     0,
			repoItems:  []domain.Product{},
			wantLimit:  20,
			wantOffset: 0,
		},
		{
			name:       "propagates repo error",
			limit:      20,
			offset:     0,
			repoErr:    repoErr,
			wantLimit:  20,
			wantOffset: 0,
			wantErr:    repoErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc, repo := setupProductTest()
			var gotLimit, gotOffset int32
			repo.listFn = func(_ context.Context, limit, offset int32) ([]domain.Product, error) {
				gotLimit, gotOffset = limit, offset
				return tc.repoItems, tc.repoErr
			}

			got, err := uc.List(context.Background(), tc.limit, tc.offset)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
			if gotLimit != tc.wantLimit || gotOffset != tc.wantOffset {
				t.Fatalf("got (%d, %d), want (%d, %d)", gotLimit, gotOffset, tc.wantLimit, tc.wantOffset)
			}
			if len(got) != tc.wantLen {
				t.Fatalf("got len=%d, want=%d", len(got), tc.wantLen)
			}
		})
	}
}

func TestProductUseCase_GetByID(t *testing.T) {
	validID := uuid.New()
	tests := []struct {
		name     string
		id       uuid.UUID
		repoItem domain.Product
		repoErr  error
		wantErr  error
	}{
		{
			name:     "returns product with valid ID",
			id:       validID,
			repoItem: domain.Product{ID: validID, Name: "Arabica Blend", Price: 990},
			wantErr:  nil,
		},
		{
			name:    "returns not found error",
			id:      uuid.New(),
			repoErr: domain.ErrProductNotFound,
			wantErr: domain.ErrProductNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc, repo := setupProductTest()
			repo.getByIDFn = func(_ context.Context, id uuid.UUID) (domain.Product, error) {
				if id != tc.id {
					t.Fatalf("got id=%v, want=%v", id, tc.id)
				}
				return tc.repoItem, tc.repoErr
			}

			got, err := uc.GetByID(context.Background(), tc.id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
			if tc.wantErr == nil && got.ID != tc.repoItem.ID {
				t.Fatalf("got id=%v, want=%v", got.ID, tc.repoItem.ID)
			}
		})
	}
}

func TestProductUseCase_Update(t *testing.T) {
	const validImg = "https://cdn.originlab.com/arabica-blend.png"

	tests := []struct {
		name     string
		id       uuid.UUID
		input    domain.UpdateProductParams
		repoErr  error
		wantName string
		wantErr  error
	}{
		{
			name:     "updates product with valid ID and valid input",
			id:       uuid.New(),
			input:    domain.UpdateProductParams{Name: "Updated Arabica Blend", Price: 1090, ImageUrl: validImg},
			wantName: "Updated Arabica Blend",
		},
		{
			name:    "returns not found when product does not exist",
			id:      uuid.New(),
			input:   domain.UpdateProductParams{Name: "Updated Robusta Blend", Price: 890, ImageUrl: validImg},
			repoErr: domain.ErrProductNotFound,
			wantErr: domain.ErrProductNotFound,
		},
		{
			name:    "rejects whitespace-only name",
			id:      uuid.New(),
			input:   domain.UpdateProductParams{Name: "   ", Price: 1090, ImageUrl: validImg},
			wantErr: domain.ErrInvalidProductName,
		},
		{
			name: "trims whitespace and updates product",
			id:   uuid.New(),
			input: domain.UpdateProductParams{
				Name:     "  Updated Arabica Blend  ",
				Price:    1090,
				ImageUrl: " " + validImg + " ",
			},
			wantName: "Updated Arabica Blend",
		},
		{
			name:    "rejects non-positive price",
			id:      uuid.New(),
			input:   domain.UpdateProductParams{Name: "Updated Arabica Blend", Price: 0, ImageUrl: validImg},
			wantErr: domain.ErrInvalidProductPrice,
		},
		{
			name:    "rejects negative price",
			id:      uuid.New(),
			input:   domain.UpdateProductParams{Name: "Updated Arabica Blend", Price: -100, ImageUrl: validImg},
			wantErr: domain.ErrInvalidProductPrice,
		},
		{
			name:    "rejects negative stock",
			id:      uuid.New(),
			input:   domain.UpdateProductParams{Name: "Updated Arabica Blend", Price: 1090, StockOnHand: -5, ImageUrl: validImg},
			wantErr: domain.ErrInvalidProductStock,
		},
		{
			name:    "rejects empty image URL",
			id:      uuid.New(),
			input:   domain.UpdateProductParams{Name: "Updated Arabica Blend", Price: 1090, ImageUrl: ""},
			wantErr: domain.ErrInvalidProductImageUrl,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repoCalled := false
			uc, repo := setupProductTest()
			repo.updateFn = func(_ context.Context, id uuid.UUID, p domain.UpdateProductParams) (domain.Product, error) {
				repoCalled = true
				if id != tc.id {
					t.Fatalf("got id=%v, want=%v", id, tc.id)
				}
				if tc.repoErr != nil {
					return domain.Product{}, tc.repoErr
				}
				return domain.Product{ID: id, Name: p.Name, Price: p.Price}, nil
			}

			got, err := uc.Update(context.Background(), tc.id, tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
			if tc.wantErr != nil && tc.repoErr == nil && repoCalled {
				t.Fatal("expected repo not to be called on validation error")
			}
			if tc.wantErr == nil && got.Name != tc.wantName {
				t.Fatalf("got name=%q, want=%q", got.Name, tc.wantName)
			}
		})
	}
}

func TestProductUseCase_Delete(t *testing.T) {
	dbErr := errors.New("db error")

	tests := []struct {
		name    string
		id      uuid.UUID
		repoErr error
		wantErr error
	}{
		{
			name:    "deletes product with valid ID and active product",
			id:      uuid.New(),
			repoErr: nil,
			wantErr: nil,
		},
		{
			name:    "returns not found error when missing or inactive",
			id:      uuid.New(),
			repoErr: domain.ErrProductNotFound,
			wantErr: domain.ErrProductNotFound,
		},
		{
			name:    "propagates unexpected repo error",
			id:      uuid.New(),
			repoErr: dbErr,
			wantErr: dbErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc, repo := setupProductTest()
			repo.deleteFn = func(_ context.Context, id uuid.UUID) error {
				if id != tc.id {
					t.Fatalf("got id=%v, want=%v", id, tc.id)
				}
				return tc.repoErr
			}

			err := uc.Delete(context.Background(), tc.id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
		})
	}
}
