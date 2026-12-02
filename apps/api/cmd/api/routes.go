package main

import (
	"context"
	"log"
	"time"

	cataloghandler "github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/handler"
	catalogpg "github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/repository"
	cataloguc "github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/usecase"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/platform/database/sqlc"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/jackc/pgx/v5/pgxpool"
)

func registerRoutes(app *fiber.App, pool *pgxpool.Pool) {
	app.Get(healthcheck.LivenessEndpoint, healthcheck.New())

	api := app.Group("/api/v1")
	api.Get("/health", healthHandler(pool))

	queries := sqlc.New(pool)

	// Catalog
	categoryRepo := catalogpg.NewCategoryRepo(queries)
	categoryUC := cataloguc.NewCategoryUseCase(categoryRepo)
	categoryHandler := cataloghandler.NewCategoryHandler(categoryUC)
	categoryHandler.RegisterRoutes(api)

	productRepo := catalogpg.NewProductRepo(queries)
	productUC := cataloguc.NewProductUseCase(productRepo)
	productHandler := cataloghandler.NewProductHandler(productUC)
	productHandler.RegisterRoutes(api)
}

func healthHandler(pool *pgxpool.Pool) fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			log.Printf("health check: db ping failed: %v", err)
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status":   "degraded",
				"database": "down",
			})
		}

		return c.JSON(fiber.Map{
			"status":   "healthy",
			"database": "ok",
		})
	}
}
