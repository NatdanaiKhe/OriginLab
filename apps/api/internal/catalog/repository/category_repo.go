package repository

import (
	"context"
	"errors"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/platform/database/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type CategoryRepo struct {
	q sqlc.Querier
}

func NewCategoryRepo(q sqlc.Querier) *CategoryRepo {
	return &CategoryRepo{q: q}
}

func (r *CategoryRepo) Create(ctx context.Context, name, description string) (domain.Category, error) {
	row, err := r.q.CreateCategory(ctx, sqlc.CreateCategoryParams{
		Name:        &name,
		Description: nullableString(description),
	})
	if err != nil {
		return domain.Category{}, err
	}
	return toDomainCategory(row.ID, row.Name, row.Description, row.CreatedAt, row.UpdatedAt), nil
}

func (r *CategoryRepo) GetByID(ctx context.Context, id int32) (domain.Category, error) {
	row, err := r.q.GetCategory(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Category{}, domain.ErrCategoryNotFound
		}
		return domain.Category{}, err
	}
	return toDomainCategory(row.ID, row.Name, row.Description, row.CreatedAt, row.UpdatedAt), nil
}

func (r *CategoryRepo) List(ctx context.Context, limit, offset int32) ([]domain.Category, error) {
	rows, err := r.q.ListCategories(ctx, sqlc.ListCategoriesParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.Category, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainCategory(row.ID, row.Name, row.Description, row.CreatedAt, row.UpdatedAt))
	}
	return out, nil
}

func (r *CategoryRepo) Update(ctx context.Context, id int32, name, description string) error {
	rows, err := r.q.UpdateCategory(ctx, sqlc.UpdateCategoryParams{
		ID:          id,
		Name:        &name,
		Description: nullableString(description),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}

func (r *CategoryRepo) Delete(ctx context.Context, id int32) error {
	rows, err := r.q.DeleteCategory(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}

func toDomainCategory(id int32, name string, description *string, createdAt, updatedAt pgtype.Timestamp) domain.Category {
	return domain.Category{
		ID:          id,
		Name:        name,
		Description: derefString(description),
		CreatedAt:   createdAt.Time,
		UpdatedAt:   updatedAt.Time,
	}
}
