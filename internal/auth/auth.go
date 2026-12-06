package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"alates/internal/models"

	"golang.org/x/crypto/bcrypt"
)

const SessionCookieName = "alates_session"

type contextKey string

const userContextKey contextKey = "alates_user"

// Manager handles password hashing and stateless HMAC-signed session cookies.
type Manager struct {
	secret []byte
}

// NewManager creates an auth Manager using the given secret key.
func NewManager(secret string) *Manager {
	return &Manager{secret: []byte(secret)}
}

// GenerateRandomSecret creates a secure 32-byte hex secret for session signing.
func GenerateRandomSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashPassword hashes a plaintext password with bcrypt.
func HashPassword(password string) (string, error) {
	if len(password) < 6 {
		return "", errors.New("password must be at least 6 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword compares a plaintext password against a bcrypt hash.
func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// CreateToken generates an HMAC-signed token encoding userID and expiry timestamp.
func (m *Manager) CreateToken(userID int64, ttl time.Duration) string {
	exp := time.Now().Add(ttl).Unix()
	payload := fmt.Sprintf("%d:%d", userID, exp)
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	sig := m.sign(encoded)
	return encoded + "." + sig
}

// ParseToken validates the HMAC signature and expiration, returning the userID.
func (m *Manager) ParseToken(token string) (int64, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return 0, errors.New("invalid token format")
	}
	encoded, sig := parts[0], parts[1]
	expectedSig := m.sign(encoded)
	if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
		return 0, errors.New("invalid token signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return 0, errors.New("invalid token payload")
	}
	fields := strings.Split(string(raw), ":")
	if len(fields) != 2 {
		return 0, errors.New("malformed token payload")
	}
	userID, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return 0, errors.New("invalid user id")
	}
	exp, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return 0, errors.New("session expired")
	}
	return userID, nil
}

func (m *Manager) sign(data string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// SetSessionCookie writes the signed session cookie to the response.
func (m *Manager) SetSessionCookie(w http.ResponseWriter, userID int64) {
	token := m.CreateToken(userID, 7*24*time.Hour)
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 3600,
	})
}

// ClearSessionCookie deletes the session cookie.
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

// WithUser stores the authenticated user in the request context.
func WithUser(ctx context.Context, user *models.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// UserFromContext retrieves the authenticated user from context, if present.
func UserFromContext(ctx context.Context) (*models.User, bool) {
	u, ok := ctx.Value(userContextKey).(*models.User)
	return u, ok && u != nil
}
