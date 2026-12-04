package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/platform/database"
	"github.com/NatdaniKhe/OriginLab/apps/api/internal/platform/database/seeds"
)

const defaultDatabaseURL = "postgres://originlab:password@localhost:5432/originlab?sslmode=disable"

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = defaultDatabaseURL
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, dbURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatalf("begin transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, seeds.CoffeeCatalogSQL); err != nil {
		log.Fatalf("execute coffee catalog seed: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("commit seed transaction: %v", err)
	}

	log.Println("coffee catalog seed completed successfully")
}
