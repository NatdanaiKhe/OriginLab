package usecase

import (
	"context"
	"strings"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/google/uuid"
)

type ProductUseCase struct {
	repo domain.ProductRepository
}

func NewProductUseCase(repo domain.ProductRepository) *ProductUseCase {
	return &ProductUseCase{repo: repo}
}

func (uc *ProductUseCase) Create(ctx context.Context, product domain.CreateProductParams) (domain.Product, error) {
	product.Name = strings.TrimSpace(product.Name)
	product.Description = strings.TrimSpace(product.Description)
	product.ImageUrl = strings.TrimSpace(product.ImageUrl)

	p := domain.Product{
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		StockOnHand: product.StockOnHand,
		ImageUrl:    product.ImageUrl,
		CategoryID:  product.CategoryID,
	}
	if err := p.Validate(); err != nil {
		return domain.Product{}, err
	}
	return uc.repo.Create(ctx, product)
}

func (uc *ProductUseCase) GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *ProductUseCase) List(ctx context.Context, limit, offset int32) ([]domain.Product, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return uc.repo.List(ctx, limit, offset)
}

func (uc *ProductUseCase) Update(ctx context.Context, id uuid.UUID, product domain.UpdateProductParams) (domain.Product, error) {
	product.Name = strings.TrimSpace(product.Name)
	product.Description = strings.TrimSpace(product.Description)
	product.ImageUrl = strings.TrimSpace(product.ImageUrl)

	p := domain.Product{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		StockOnHand: product.StockOnHand,
		ImageUrl:    product.ImageUrl,
		CategoryID:  product.CategoryID,
	}
	if err := p.Validate(); err != nil {
		return domain.Product{}, err
	}

	updatedProduct, err := uc.repo.Update(ctx, id, product)

	return updatedProduct, err
}

func (uc *ProductUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.repo.Delete(ctx, id)
}
