// internal/auth/jwt.go
package auth

import (
	"context"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/thethan/golfscore/internal/log"
	"net/http"
	"strings"
	"time"
)

type UserID string

func WithUserID(ctx context.Context, id UserID) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

func UserIDFromContext(ctx context.Context) UserID {
	v := ctx.Value(userIDKey)
	if v == nil {
		return ""
	}
	if id, ok := v.(UserID); ok {
		return id
	}
	return ""
}

type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

type JWTManager struct {
	logger *log.Logger
	cfg    JWTConfig
}

type jwtClaims struct {
	UserID string `json:"uid"`
	jwt.RegisteredClaims
}

func NewJWTManager(log *log.Logger, cfg JWTConfig) *JWTManager {
	return &JWTManager{logger: log, cfg: cfg}
}

func (m *JWTManager) Sign(userID UserID) (string, error) {
	now := time.Now()
	claims := jwtClaims{
		UserID: string(userID),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.cfg.Expiration)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.cfg.Secret))
}

var ErrInvalidToken = errors.New("invalid token")

func (m *JWTManager) Parse(tokenStr string) (UserID, error) {
	tkn, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(m.cfg.Secret), nil
	})
	if err != nil {
		m.logger.Info("hitting api with invalid token", "error", err.Error(), "token", tokenStr)
		return "", ErrInvalidToken
	}

	if !tkn.Valid {
		m.logger.Info("hitting api with invalid token", "token", tkn.Raw, "headers", tkn.Header)
		return "", ErrInvalidToken
	}

	claims, ok := tkn.Claims.(*jwtClaims)
	if !ok || claims.UserID == "" {
		return "", ErrInvalidToken
	}
	return UserID(claims.UserID), nil
}

func Middleware(mgr *JWTManager) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authz := r.Header.Get("Authorization")
			if authz == "" {
				http.Error(w, "missing Authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(authz, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				http.Error(w, "invalid Authorization header", http.StatusUnauthorized)
				return
			}

			userID, err := mgr.Parse(parts[1])
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			ctx := WithUserID(r.Context(), userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
