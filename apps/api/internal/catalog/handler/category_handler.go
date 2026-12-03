package handler

import (
	"errors"
	"strconv"
	"time"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/usecase"
	"github.com/gofiber/fiber/v3"
)

type CategoryHandler struct {
	uc *usecase.CategoryUseCase
}

func NewCategoryHandler(uc *usecase.CategoryUseCase) *CategoryHandler {
	return &CategoryHandler{uc: uc}
}

func (h *CategoryHandler) RegisterRoutes(r fiber.Router) {
	g := r.Group("/categories")
	g.Get("/", h.List)
	g.Get("/:id", h.GetByID)
	g.Post("/", h.Create)
	g.Put("/:id", h.Update)
	g.Delete("/:id", h.Delete)
}

type categoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type categoryResponse struct {
	ID          int32     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *CategoryHandler) List(c fiber.Ctx) error {
	limit := int32(fiber.Query(c, "limit", 20))
	offset := int32(fiber.Query(c, "offset", 0))

	items, err := h.uc.List(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list categories"})
	}

	res := make([]categoryResponse, 0, len(items))
	for _, item := range items {
		res = append(res, toCategoryResponse(item))
	}
	return c.JSON(fiber.Map{"data": res})
}

func (h *CategoryHandler) GetByID(c fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid category id"})
	}

	cat, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrCategoryNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get category"})
	}

	return c.JSON(fiber.Map{"data": toCategoryResponse(cat)})
}

func (h *CategoryHandler) Create(c fiber.Ctx) error {
	var req categoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	cat, err := h.uc.Create(c.Context(), req.Name, req.Description)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCategoryName) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create category"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": toCategoryResponse(cat)})
}

func (h *CategoryHandler) Update(c fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid category id"})
	}

	var req categoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if err := h.uc.Update(c.Context(), id, req.Name, req.Description); err != nil {
		if errors.Is(err, domain.ErrInvalidCategoryName) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		if errors.Is(err, domain.ErrCategoryNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update category"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *CategoryHandler) Delete(c fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid category id"})
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		if errors.Is(err, domain.ErrCategoryNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete category"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func parseIDParam(c fiber.Ctx) (int32, error) {
	v, err := strconv.ParseInt(c.Params("id"), 10, 32)
	return int32(v), err
}

func toCategoryResponse(c domain.Category) categoryResponse {
	return categoryResponse{
		ID:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}
