package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const cookieName = "plan_session"

// Manager checks the single demo account. When DEMO_PASSWORD is set, the
// password comes from the environment and is bcrypt-hashed in memory at
// startup. When it is not set, the app runs in open mode with no sign-in.
// Nothing is hardcoded.
type Manager struct {
	user string
	hash []byte
	open bool
}

// Open reports whether the app runs without a sign-in.
func (m *Manager) Open() bool { return m.open }

func NewFromEnv() (*Manager, error) {
	user := os.Getenv("DEMO_USER")
	if user == "" {
		user = "demo"
	}
	pw := os.Getenv("DEMO_PASSWORD")
	if pw == "" {
		return &Manager{user: user, open: true}, nil
	}
	return New(user, pw)
}

func New(user, password string) (*Manager, error) {
	if user == "" || password == "" {
		return nil, errors.New("username and password are required")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Manager{user: user, hash: hash}, nil
}

func (m *Manager) User() string { return m.user }

func (m *Manager) Check(user, password string) bool {
	if m.open {
		return true
	}
	if subtle.ConstantTimeCompare([]byte(user), []byte(m.user)) != 1 {
		// Still run bcrypt so the timing doesn't reveal which field was wrong.
		_ = bcrypt.CompareHashAndPassword(m.hash, []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword(m.hash, []byte(password)) == nil
}

func RandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func SetSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   os.Getenv("SECURE_COOKIES") == "1",
		Expires:  expires,
	})
}

func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   os.Getenv("SECURE_COOKIES") == "1",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func ReadSessionCookie(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}
