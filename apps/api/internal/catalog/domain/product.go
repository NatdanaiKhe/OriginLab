package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrProductNotFound        = errors.New("product not found")
	ErrInvalidProductName     = errors.New("invalid product name")
	ErrInvalidProductPrice    = errors.New("invalid product price")
	ErrInvalidProductStock    = errors.New("invalid product stock")
	ErrInvalidProductCategory = errors.New("invalid product category")
	ErrInvalidProductImageUrl = errors.New("invalid product image URL")
)

type Product struct {
	ID          uuid.UUID
	Name        string
	Description string
	Price       int32
	StockOnHand int32
	ImageUrl    string
	CategoryID  *int32
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateProductParams struct {
	Name        string
	Description string
	Price       int32
	StockOnHand int32
	ImageUrl    string
	CategoryID  *int32
}

type UpdateProductParams struct {
	ID          uuid.UUID
	Name        string
	Description string
	Price       int32
	StockOnHand int32
	ImageUrl    string
	CategoryID  *int32
}

type ProductRepository interface {
	Create(ctx context.Context, params CreateProductParams) (Product, error)
	GetByID(ctx context.Context, id uuid.UUID) (Product, error)
	List(ctx context.Context, limit, offset int32) ([]Product, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateProductParams) (Product, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

func (p *Product) Validate() error {
	if p.Name == "" {
		return ErrInvalidProductName
	}
	if p.Price <= 0 {
		return ErrInvalidProductPrice
	}
	if p.StockOnHand < 0 {
		return ErrInvalidProductStock
	}
	if p.ImageUrl == "" {
		return ErrInvalidProductImageUrl
	}
	if p.CategoryID != nil && *p.CategoryID <= 0 {
		return ErrInvalidProductCategory
	}
	return nil
}
