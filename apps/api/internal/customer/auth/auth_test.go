package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testSecret    = "local-dev-secret-key-at-least-32-bytes"
	testProjectID = "proj-originlab-dev"
)

func signHS256Token(t *testing.T, secret string, claims jwtClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign HS256 token: %v", err)
	}
	return signed
}

func TestNewHS256Verifier(t *testing.T) {
	tests := []struct {
		name      string
		secret    string
		projectID string
		wantErr   error
	}{
		{
			name:      "valid config",
			secret:    testSecret,
			projectID: testProjectID,
			wantErr:   nil,
		},
		{
			name:      "missing secret",
			secret:    "",
			projectID: testProjectID,
			wantErr:   ErrMissingConfig,
		},
		{
			name:      "missing projectID",
			secret:    testSecret,
			projectID: "",
			wantErr:   ErrMissingConfig,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v, err := NewHS256Verifier(tc.secret, tc.projectID)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
			if tc.wantErr == nil && v == nil {
				t.Fatal("expected non-nil verifier")
			}
		})
	}
}

func TestHS256Verifier_Verify(t *testing.T) {
	verifier, err := NewHS256Verifier(testSecret, testProjectID)
	if err != nil {
		t.Fatalf("unexpected error creating verifier: %v", err)
	}

	// Ensure HS256Verifier satisfies TokenVerifier interface.
	var _ TokenVerifier = verifier

	now := time.Now()
	validClaims := jwtClaims{
		Email:     "customer@originlab.coffee",
		ProjectID: testProjectID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	t.Run("valid HS256 token", func(t *testing.T) {
		raw := signHS256Token(t, testSecret, validClaims)

		got, err := verifier.Verify(raw)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if got.Sub != "user-123" {
			t.Errorf("expected Sub %q, got %q", "user-123", got.Sub)
		}
		if got.Email != "customer@originlab.coffee" {
			t.Errorf("expected Email %q, got %q", "customer@originlab.coffee", got.Email)
		}
		if got.ProjectID != testProjectID {
			t.Errorf("expected ProjectID %q, got %q", testProjectID, got.ProjectID)
		}
	})

	t.Run("rejects alg none", func(t *testing.T) {
		tok := jwt.NewWithClaims(jwt.SigningMethodNone, validClaims)
		raw, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
		if err != nil {
			t.Fatalf("failed to sign none token: %v", err)
		}

		_, err = verifier.Verify(raw)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("rejects wrong symmetric alg (HS384)", func(t *testing.T) {
		tok := jwt.NewWithClaims(jwt.SigningMethodHS384, validClaims)
		raw, err := tok.SignedString([]byte(testSecret))
		if err != nil {
			t.Fatalf("failed to sign HS384 token: %v", err)
		}

		_, err = verifier.Verify(raw)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("rejects RS256 alg", func(t *testing.T) {
		privKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("failed to generate RSA key: %v", err)
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, validClaims)
		raw, err := tok.SignedString(privKey)
		if err != nil {
			t.Fatalf("failed to sign RS256 token: %v", err)
		}

		_, err = verifier.Verify(raw)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("rejects expired token", func(t *testing.T) {
		expired := validClaims
		expired.ExpiresAt = jwt.NewNumericDate(now.Add(-5 * time.Minute))
		raw := signHS256Token(t, testSecret, expired)

		_, err := verifier.Verify(raw)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("rejects token without exp claim", func(t *testing.T) {
		noExp := validClaims
		noExp.ExpiresAt = nil
		raw := signHS256Token(t, testSecret, noExp)

		_, err := verifier.Verify(raw)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("rejects invalid signature", func(t *testing.T) {
		raw := signHS256Token(t, "wrong-secret-key", validClaims)

		_, err := verifier.Verify(raw)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("rejects malformed token", func(t *testing.T) {
		_, err := verifier.Verify("not.a.jwt")
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("rejects wrong projectId", func(t *testing.T) {
		otherProject := validClaims
		otherProject.ProjectID = "proj-other-tenant"
		raw := signHS256Token(t, testSecret, otherProject)

		_, err := verifier.Verify(raw)
		if !errors.Is(err, ErrProjectMismatch) {
			t.Fatalf("expected ErrProjectMismatch, got %v", err)
		}
	})
}
