package auth

import (
    "errors"
    "net/http"
    "os"
    "strings"
    "time"

    jwt "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID string `json:"user_id"`
    jwt.RegisteredClaims
}

func GetJWTSecret() string {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        return "secret"
    }
    return secret
}

func ValidateToken(tokenStr string, secret string) (*Claims, error) {
    if tokenStr == "" {
        return nil, errors.New("token missing")
    }
    token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(secret), nil
    })
    if err != nil {
        return nil, err
    }
    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, errors.New("invalid token")
    }
    return claims, nil
}

func ExtractBearerToken(r *http.Request) string {
    header := r.Header.Get("Authorization")
    if header != "" {
        parts := strings.Fields(header)
        if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
            return strings.TrimSpace(parts[1])
        }
    }
    return strings.TrimSpace(r.URL.Query().Get("token"))
}

func GenerateToken(userID string, secret string) (string, error) {
    claims := Claims{
        UserID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}
