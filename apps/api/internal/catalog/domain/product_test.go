package domain_test

import (
	"errors"
	"testing"

	"github.com/NatdaniKhe/OriginLab/apps/api/internal/catalog/domain"
)

func int32Ptr(v int32) *int32 {
	return &v
}

func TestProduct_Validate(t *testing.T) {
	tests := []struct {
		name    string
		product domain.Product
		wantErr error
	}{
		{
			name: "valid product without optional fields",
			product: domain.Product{
				Name:        "Arabica Blend",
				Price:       990,
				StockOnHand: 0,
				ImageUrl:    "https://cdn.originlab.com/arabica.png",
			},
		},
		{
			name: "valid product with category ID",
			product: domain.Product{
				Name:        "Arabica Blend",
				Description: "Single origin",
				Price:       990,
				StockOnHand: 10,
				ImageUrl:    "https://cdn.originlab.com/arabica.png",
				CategoryID:  int32Ptr(1),
			},
		},
		{
			name: "empty name",
			product: domain.Product{
				Name:     "",
				Price:    990,
				ImageUrl: "https://cdn.originlab.com/arabica.png",
			},
			wantErr: domain.ErrInvalidProductName,
		},
		{
			name: "zero price",
			product: domain.Product{
				Name:     "Arabica Blend",
				Price:    0,
				ImageUrl: "https://cdn.originlab.com/arabica.png",
			},
			wantErr: domain.ErrInvalidProductPrice,
		},
		{
			name: "negative price",
			product: domain.Product{
				Name:     "Arabica Blend",
				Price:    -50,
				ImageUrl: "https://cdn.originlab.com/arabica.png",
			},
			wantErr: domain.ErrInvalidProductPrice,
		},
		{
			name: "negative stock",
			product: domain.Product{
				Name:        "Arabica Blend",
				Price:       990,
				StockOnHand: -1,
				ImageUrl:    "https://cdn.originlab.com/arabica.png",
			},
			wantErr: domain.ErrInvalidProductStock,
		},
		{
			name: "empty image URL",
			product: domain.Product{
				Name:     "Arabica Blend",
				Price:    990,
				ImageUrl: "",
			},
			wantErr: domain.ErrInvalidProductImageUrl,
		},
		{
			name: "zero category ID",
			product: domain.Product{
				Name:       "Arabica Blend",
				Price:      990,
				ImageUrl:   "https://cdn.originlab.com/arabica.png",
				CategoryID: int32Ptr(0),
			},
			wantErr: domain.ErrInvalidProductCategory,
		},
		{
			name: "negative category ID",
			product: domain.Product{
				Name:       "Arabica Blend",
				Price:      990,
				ImageUrl:   "https://cdn.originlab.com/arabica.png",
				CategoryID: int32Ptr(-2),
			},
			wantErr: domain.ErrInvalidProductCategory,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.product.Validate()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want=%v", err, tc.wantErr)
			}
		})
	}
}
