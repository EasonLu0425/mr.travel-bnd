package middleware

import (
	"strings"
	jwtpkg "backend/pkg/jwt"
	"backend/pkg/response"
	"github.com/labstack/echo/v4"
)

type AuthMiddleware struct{ jwt *jwtpkg.Manager }

func NewAuthMiddleware(j *jwtpkg.Manager) *AuthMiddleware { return &AuthMiddleware{jwt: j} }

func (m *AuthMiddleware) JWT() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			h := c.Request().Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				return response.Unauthorized(c, "missing token")
			}
			claims, err := m.jwt.Parse(strings.TrimPrefix(h, "Bearer "))
			if err != nil || claims.Type != "access" {
				return response.Unauthorized(c, "invalid or expired token")
			}
			c.Set("user_id", claims.UserID.String())
			c.Set("user_email", claims.Email)
			return next(c)
		}
	}
}
