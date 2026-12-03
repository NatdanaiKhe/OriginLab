package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/platform/database/sqlc"
)

type ProductRepo struct {
	q sqlc.Querier
}

func NewProductRepo(q sqlc.Querier) *ProductRepo {
	return &ProductRepo{q: q}
}

func (r *ProductRepo) Create(ctx context.Context, createParams domain.CreateProductParams) (domain.Product, error) {
	row, err := r.q.CreateProduct(ctx, sqlc.CreateProductParams{
		Name:        createParams.Name,
		Description: nullableString(createParams.Description),
		Price:       createParams.Price,
		StockOnHand: createParams.StockOnHand,
		ImageUrl:    nullableString(createParams.ImageUrl),
		CategoryID:  createParams.CategoryID,
	})
	if err != nil {
		return domain.Product{}, mapProductErr(err)
	}
	return toDomainProduct(row.ID, row.Name, row.Description, row.Price, row.StockOnHand, row.ImageUrl, row.CategoryID, row.CreatedAt, row.UpdatedAt), nil
}

func (r *ProductRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	row, err := r.q.GetProduct(ctx, id)
	if err != nil {
		return domain.Product{}, mapProductErr(err)
	}
	return toDomainProduct(row.ID, row.Name, row.Description, row.Price, row.StockOnHand, row.ImageUrl, row.CategoryID, row.CreatedAt, row.UpdatedAt), nil
}

func (r *ProductRepo) List(ctx context.Context, limit, offset int32) ([]domain.Product, error) {
	rows, err := r.q.ListProducts(ctx, sqlc.ListProductsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	out := make([]domain.Product, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainProduct(row.ID, row.Name, row.Description, row.Price, row.StockOnHand, row.ImageUrl, row.CategoryID, row.CreatedAt, row.UpdatedAt))
	}
	return out, nil
}

func (r *ProductRepo) Update(ctx context.Context, id uuid.UUID, updateParams domain.UpdateProductParams) (domain.Product, error) {
	row, err := r.q.UpdateProduct(ctx, sqlc.UpdateProductParams{
		ID:          id,
		Name:        updateParams.Name,
		Description: nullableString(updateParams.Description),
		Price:       updateParams.Price,
		StockOnHand: updateParams.StockOnHand,
		ImageUrl:    nullableString(updateParams.ImageUrl),
		CategoryID:  updateParams.CategoryID,
	})
	if err != nil {
		return domain.Product{}, mapProductErr(err)
	}
	return toDomainProduct(row.ID, row.Name, row.Description, row.Price, row.StockOnHand, row.ImageUrl, row.CategoryID, row.CreatedAt, row.UpdatedAt), nil
}

func (r *ProductRepo) Delete(ctx context.Context, id uuid.UUID) error {
	rows, err := r.q.DeleteProduct(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}

func toDomainProduct(id uuid.UUID, name string, description *string, price, stockOnHand int32, imageURL *string, categoryID *int32, createdAt, updatedAt time.Time) domain.Product {
	return domain.Product{
		ID:          id,
		Name:        name,
		Description: derefString(description),
		Price:       price,
		StockOnHand: stockOnHand,
		ImageUrl:    derefString(imageURL),
		CategoryID:  categoryID,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}
}

func mapProductErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrProductNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.ErrInvalidProductCategory
	}
	return err
}
