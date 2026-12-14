package auth

import (
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

// Sentinel errors returned by TokenVerifier implementations.
var (
	ErrInvalidToken    = errors.New("invalid token")
	ErrProjectMismatch = errors.New("token projectId does not match configured project")
	ErrMissingConfig   = errors.New("jwt secret and projectId are required")
)

// Claims holds the verified identity fields extracted from an AuthCore JWT.
type Claims struct {
	Sub       string
	Email     string
	ProjectID string
}

// TokenVerifier validates a raw JWT string and returns its parsed claims.
type TokenVerifier interface {
	Verify(rawToken string) (*Claims, error)
}

type jwtClaims struct {
	Email     string `json:"email"`
	ProjectID string `json:"projectId"`
	jwt.RegisteredClaims
}

// HS256Verifier verifies AuthCore JWTs signed with a shared HS256 secret (for local dev).
type HS256Verifier struct {
	secret    []byte
	projectID string
}

// NewHS256Verifier creates an HS256Verifier using the secret and projectID loaded from config/env.
func NewHS256Verifier(secret, projectID string) (*HS256Verifier, error) {
	if secret == "" || projectID == "" {
		return nil, ErrMissingConfig
	}
	return &HS256Verifier{
		secret:    []byte(secret),
		projectID: projectID,
	}, nil
}

// Verify parses rawToken, enforces HS256, validates signature and expiry, and checks projectId.
func (v *HS256Verifier) Verify(rawToken string) (*Claims, error) {
	var parsed jwtClaims

	token, err := jwt.ParseWithClaims(
		rawToken,
		&parsed,
		func(t *jwt.Token) (any, error) {
			return v.secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	if parsed.ProjectID != v.projectID {
		return nil, ErrProjectMismatch
	}

	return &Claims{
		Sub:       parsed.Subject,
		Email:     parsed.Email,
		ProjectID: parsed.ProjectID,
	}, nil
}
