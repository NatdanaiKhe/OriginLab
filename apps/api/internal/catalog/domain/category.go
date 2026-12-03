package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrCategoryNotFound    = errors.New("category not found")
	ErrInvalidCategoryName = errors.New("category name is required")
)

type Category struct {
	ID          int32
	Name        string
	Description string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CategoryRepository interface {
	Create(ctx context.Context, name, description string) (Category, error)
	GetByID(ctx context.Context, id int32) (Category, error)
	List(ctx context.Context, limit, offset int32) ([]Category, error)
	Update(ctx context.Context, id int32, name, description string) error
	Delete(ctx context.Context, id int32) error
}
