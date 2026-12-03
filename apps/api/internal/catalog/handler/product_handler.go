package handler

import (
	"errors"
	"time"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/usecase"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/platform/httpx"
	"github.com/gofiber/fiber/v3"
)

type ProductHandler struct {
	uc *usecase.ProductUseCase
}

func NewProductHandler(uc *usecase.ProductUseCase) *ProductHandler {
	return &ProductHandler{uc: uc}
}

func (h *ProductHandler) RegisterRoutes(r fiber.Router) {
	g := r.Group("/products")
	g.Get("/", h.List)
	g.Get("/:id", h.GetByID)
	g.Post("/", h.Create)
	g.Put("/:id", h.Update)
	g.Delete("/:id", h.Delete)
}

type productRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int32  `json:"price"`
	StockOnHand int32  `json:"stock_on_hand"`
	ImageUrl    string `json:"image_url"`
	CategoryID  *int32 `json:"category_id"`
}

type productResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Price       int32     `json:"price"`
	StockOnHand int32     `json:"stock_on_hand"`
	ImageUrl    string    `json:"image_url"`
	CategoryID  *int32    `json:"category_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *ProductHandler) Create(c fiber.Ctx) error {
	var req productRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	item, err := h.uc.Create(c.Context(), domain.CreateProductParams{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		StockOnHand: req.StockOnHand,
		ImageUrl:    req.ImageUrl,
		CategoryID:  req.CategoryID,
	})
	if err != nil {
		return mapProductError(c, err, "failed to create product")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": toProductResponse(item)})
}

func (h *ProductHandler) GetByID(c fiber.Ctx) error {
	id, err := httpx.ParseUUIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid product ID"})
	}

	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return mapProductError(c, err, "failed to get product")
	}

	return c.JSON(fiber.Map{"data": toProductResponse(item)})
}

func (h *ProductHandler) List(c fiber.Ctx) error {
	limit := int32(fiber.Query[int](c, "limit", 20))
	offset := int32(fiber.Query[int](c, "offset", 0))

	items, err := h.uc.List(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list products"})
	}

	res := make([]productResponse, 0, len(items))
	for _, item := range items {
		res = append(res, toProductResponse(item))
	}
	return c.JSON(fiber.Map{"data": res})
}
func (h *ProductHandler) Update(c fiber.Ctx) error {
	id, err := httpx.ParseUUIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid product ID"})
	}

	var req productRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	updatedItem, err := h.uc.Update(c.Context(), id, domain.UpdateProductParams{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		StockOnHand: req.StockOnHand,
		ImageUrl:    req.ImageUrl,
		CategoryID:  req.CategoryID,
	})
	if err != nil {
		return mapProductError(c, err, "failed to update product")
	}

	return c.JSON(fiber.Map{"data": toProductResponse(updatedItem)})
}

func (h *ProductHandler) Delete(c fiber.Ctx) error {
	id, err := httpx.ParseUUIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid product ID"})
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		return mapProductError(c, err, "failed to delete product")
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

func mapProductError(c fiber.Ctx, err error, fallbackMsg string) error {
	switch {
	case errors.Is(err, domain.ErrInvalidProductName),
		errors.Is(err, domain.ErrInvalidProductPrice),
		errors.Is(err, domain.ErrInvalidProductStock),
		errors.Is(err, domain.ErrInvalidProductImageUrl),
		errors.Is(err, domain.ErrInvalidProductCategory):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, domain.ErrProductNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fallbackMsg})
	}
}

func toProductResponse(p domain.Product) productResponse {
	return productResponse{
		ID:          p.ID.String(),
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		StockOnHand: p.StockOnHand,
		ImageUrl:    p.ImageUrl,
		CategoryID:  p.CategoryID,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
