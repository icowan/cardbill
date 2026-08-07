package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/icowan/cardbill/internal/encode"
)

type accountContextKey string

const accountIDKey accountContextKey = "mingzhang-account-id"

type Claims struct {
	AccountID uint `json:"accountId"`
	jwt.RegisteredClaims
}
type Manager struct {
	key       []byte
	issuer    string
	accessTTL time.Duration
}

func NewManager(key, issuer string, accessTTL time.Duration) *Manager {
	return &Manager{key: []byte(key), issuer: issuer, accessTTL: accessTTL}
}
func (m *Manager) AccessToken(accountID uint) (string, error) {
	now := time.Now().UTC()
	claims := Claims{AccountID: accountID, RegisteredClaims: jwt.RegisteredClaims{Issuer: m.issuer, Subject: "access", IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL))}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.key)
}
func (m *Manager) ParseAccess(token string) (uint, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return m.key, nil
	})
	if err != nil || !parsed.Valid {
		return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "登录已失效")
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || claims.AccountID == 0 || claims.Issuer != m.issuer {
		return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "登录已失效")
	}
	return claims.AccountID, nil
}
func NewRefreshToken() (plain, hash string, err error) {
	raw := make([]byte, 32)
	if _, err = rand.Read(raw); err != nil {
		return "", "", err
	}
	plain = base64.RawURLEncoding.EncodeToString(raw)
	hash = HashToken(plain)
	return
}
func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}
func WithAccountID(ctx context.Context, accountID uint) context.Context {
	return context.WithValue(ctx, accountIDKey, accountID)
}
func AccountID(ctx context.Context) (uint, bool) {
	v, ok := ctx.Value(accountIDKey).(uint)
	return v, ok
}
func Middleware(manager *Manager, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			encode.FinanceErrorEncoder(r.Context(), encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录"), w)
			return
		}
		accountID, err := manager.ParseAccess(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			encode.FinanceErrorEncoder(r.Context(), err, w)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithAccountID(r.Context(), accountID)))
	})
}
