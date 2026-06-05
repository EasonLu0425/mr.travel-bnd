package jwt

import (
	"fmt"
	"time"
	"backend/internal/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Type   string    `json:"type"`
	jwt.RegisteredClaims
}

type Manager struct{ secret []byte; ae, re time.Duration }

func NewManager(cfg *config.Config) *Manager {
	return &Manager{secret: []byte(cfg.JWT.Secret), ae: cfg.JWT.AccessExpire, re: cfg.JWT.RefreshExpire}
}

func (m *Manager) Access(id uuid.UUID, email string) (string, error)  { return m.gen(id, email, "access", m.ae) }
func (m *Manager) Refresh(id uuid.UUID, email string) (string, error) { return m.gen(id, email, "refresh", m.re) }

func (m *Manager) gen(id uuid.UUID, email, typ string, exp time.Duration) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID: id, Email: email, Type: typ,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(exp)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	return t.SignedString(m.secret)
}

func (m *Manager) Parse(tok string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tok, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected alg: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil { return nil, err }
	c, ok := t.Claims.(*Claims)
	if !ok || !t.Valid { return nil, fmt.Errorf("invalid") }
	return c, nil
}
