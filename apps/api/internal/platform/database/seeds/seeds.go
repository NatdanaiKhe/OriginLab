package seeds

import _ "embed"

// CoffeeCatalogSQL seeds the default coffee categories and 18 products idempotently.
//
//go:embed seed_coffee_catalog.sql
var CoffeeCatalogSQL string
