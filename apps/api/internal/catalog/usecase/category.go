package usecase

import (
	"context"
	"strings"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
)

type CategoryUseCase struct {
	repo domain.CategoryRepository
}

func NewCategoryUseCase(repo domain.CategoryRepository) *CategoryUseCase {
	return &CategoryUseCase{repo: repo}
}

func (uc *CategoryUseCase) Create(ctx context.Context, name, description string) (domain.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Category{}, domain.ErrInvalidCategoryName
	}
	return uc.repo.Create(ctx, name, strings.TrimSpace(description))
}

func (uc *CategoryUseCase) GetByID(ctx context.Context, id int32) (domain.Category, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *CategoryUseCase) List(ctx context.Context, limit, offset int32) ([]domain.Category, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return uc.repo.List(ctx, limit, offset)
}

func (uc *CategoryUseCase) Update(ctx context.Context, id int32, name, description string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.ErrInvalidCategoryName
	}
	return uc.repo.Update(ctx, id, name, strings.TrimSpace(description))
}

func (uc *CategoryUseCase) Delete(ctx context.Context, id int32) error {
	return uc.repo.Delete(ctx, id)
}
