package auth

import "testing"

func TestJWTGenerateAndValidate(t *testing.T) {
    secret := "test-secret"
    token, err := GenerateToken("user-123", secret)
    if err != nil {
        t.Fatal(err)
    }
    claims, err := ValidateToken(token, secret)
    if err != nil {
        t.Fatal(err)
    }
    if claims.UserID != "user-123" {
        t.Fatalf("expected user-123, got %s", claims.UserID)
    }
}
