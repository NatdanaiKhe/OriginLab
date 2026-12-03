package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/usecase"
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

func setupCategoryTest() (*usecase.CategoryUseCase, *mockCategoryRepo) {
	repo := &mockCategoryRepo{}
	return usecase.NewCategoryUseCase(repo), repo
}

func TestCategoryUseCase_Create(t *testing.T) {
	dbErr := errors.New("db error")

	tests := []struct {
		name     string
		inName   string
		inDesc   string
		repoErr  error
		wantName string
		wantDesc string
		wantErr  error
	}{
		{
			name:     "trims name and description and creates category",
			inName:   "  Coffee Beans  ",
			inDesc:   "  Roasted beans  ",
			wantName: "Coffee Beans",
			wantDesc: "Roasted beans",
		},
		{
			name:    "rejects empty name",
			inName:  "",
			inDesc:  "Desc",
			wantErr: domain.ErrInvalidCategoryName,
		},
		{
			name:    "rejects whitespace-only name",
			inName:  "   ",
			inDesc:  "Desc",
			wantErr: domain.ErrInvalidCategoryName,
		},
		{
			name:    "propagates repo error",
			inName:  "Coffee Beans",
			repoErr: dbErr,
			wantErr: dbErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repoCalled := false
			uc, repo := setupCategoryTest()
			repo.createFn = func(_ context.Context, name, desc string) (domain.Category, error) {
				repoCalled = true
				if tc.repoErr != nil {
					return domain.Category{}, tc.repoErr
				}
				return domain.Category{ID: 1, Name: name, Description: desc}, nil
			}

			got, err := uc.Create(context.Background(), tc.inName, tc.inDesc)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
			if tc.wantErr != nil && tc.repoErr == nil && repoCalled {
				t.Fatal("expected repo not to be called on validation error")
			}
			if tc.wantErr == nil && (got.Name != tc.wantName || got.Description != tc.wantDesc) {
				t.Fatalf("got (%q, %q), want (%q, %q)", got.Name, got.Description, tc.wantName, tc.wantDesc)
			}
		})
	}
}

func TestCategoryUseCase_GetByID(t *testing.T) {
	tests := []struct {
		name     string
		id       int32
		repoItem domain.Category
		repoErr  error
		wantErr  error
	}{
		{
			name:     "returns category when found",
			id:       1,
			repoItem: domain.Category{ID: 1, Name: "Coffee"},
		},
		{
			name:    "returns not found error",
			id:      99,
			repoErr: domain.ErrCategoryNotFound,
			wantErr: domain.ErrCategoryNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc, repo := setupCategoryTest()
			repo.getByIDFn = func(_ context.Context, id int32) (domain.Category, error) {
				if id != tc.id {
					t.Fatalf("got id=%d, want=%d", id, tc.id)
				}
				return tc.repoItem, tc.repoErr
			}

			got, err := uc.GetByID(context.Background(), tc.id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
			if tc.wantErr == nil && got.ID != tc.repoItem.ID {
				t.Fatalf("got id=%d, want=%d", got.ID, tc.repoItem.ID)
			}
		})
	}
}

func TestCategoryUseCase_List(t *testing.T) {
	dbErr := errors.New("db error")

	tests := []struct {
		name       string
		limit      int32
		offset     int32
		repoItems  []domain.Category
		repoErr    error
		wantLimit  int32
		wantOffset int32
		wantLen    int
		wantErr    error
	}{
		{
			name:       "returns categories with valid pagination",
			limit:      10,
			offset:     5,
			repoItems:  []domain.Category{{ID: 1, Name: "Coffee"}, {ID: 2, Name: "Tea"}},
			wantLimit:  10,
			wantOffset: 5,
			wantLen:    2,
		},
		{
			name:       "clamps negative limit and offset",
			limit:      -1,
			offset:     -10,
			repoItems:  []domain.Category{},
			wantLimit:  20,
			wantOffset: 0,
		},
		{
			name:       "clamps limit over 100",
			limit:      200,
			offset:     0,
			repoItems:  []domain.Category{},
			wantLimit:  20,
			wantOffset: 0,
		},
		{
			name:       "propagates repo error",
			limit:      20,
			offset:     0,
			repoErr:    dbErr,
			wantLimit:  20,
			wantOffset: 0,
			wantErr:    dbErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc, repo := setupCategoryTest()
			var gotLimit, gotOffset int32
			repo.listFn = func(_ context.Context, limit, offset int32) ([]domain.Category, error) {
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

func TestCategoryUseCase_Update(t *testing.T) {
	tests := []struct {
		name     string
		id       int32
		inName   string
		inDesc   string
		repoErr  error
		wantName string
		wantDesc string
		wantErr  error
	}{
		{
			name:     "trims and updates category",
			id:       1,
			inName:   "  Tea  ",
			inDesc:   "  Green & black tea  ",
			wantName: "Tea",
			wantDesc: "Green & black tea",
		},
		{
			name:    "rejects whitespace-only name",
			id:      1,
			inName:  "   ",
			wantErr: domain.ErrInvalidCategoryName,
		},
		{
			name:    "returns not found error",
			id:      99,
			inName:  "Tea",
			repoErr: domain.ErrCategoryNotFound,
			wantErr: domain.ErrCategoryNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repoCalled := false
			uc, repo := setupCategoryTest()
			repo.updateFn = func(_ context.Context, id int32, name, desc string) error {
				repoCalled = true
				if id != tc.id {
					t.Fatalf("got id=%d, want=%d", id, tc.id)
				}
				if tc.wantErr == nil && (name != tc.wantName || desc != tc.wantDesc) {
					t.Fatalf("got (%q, %q), want (%q, %q)", name, desc, tc.wantName, tc.wantDesc)
				}
				return tc.repoErr
			}

			err := uc.Update(context.Background(), tc.id, tc.inName, tc.inDesc)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
			if tc.wantErr != nil && tc.repoErr == nil && repoCalled {
				t.Fatal("expected repo not to be called on validation error")
			}
		})
	}
}

func TestCategoryUseCase_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      int32
		repoErr error
		wantErr error
	}{
		{
			name: "deletes category successfully",
			id:   1,
		},
		{
			name:    "returns not found error",
			id:      99,
			repoErr: domain.ErrCategoryNotFound,
			wantErr: domain.ErrCategoryNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc, repo := setupCategoryTest()
			repo.deleteFn = func(_ context.Context, id int32) error {
				if id != tc.id {
					t.Fatalf("got id=%d, want=%d", id, tc.id)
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
