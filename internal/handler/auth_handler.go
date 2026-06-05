package handler

import (
	"backend/internal/service"
	"backend/pkg/response"
	"github.com/labstack/echo/v4"
)

type AuthHandler struct{ svc service.AuthService }

func NewAuthHandler(s service.AuthService) *AuthHandler { return &AuthHandler{s} }

type registerReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required"`
}
type loginReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
type refreshReq struct{ RefreshToken string `json:"refresh_token" validate:"required"` }

func (h *AuthHandler) Register(c echo.Context) error {
	var req registerReq
	if err := c.Bind(&req); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	if err := c.Validate(&req); err != nil { return response.BadRequest(c, "VALIDATION_ERROR", err.Error()) }
	res, err := h.svc.Register(c.Request().Context(), req.Email, req.Password, req.Name)
	if err != nil {
		if err == service.ErrEmailExists { return response.Conflict(c, "EMAIL_EXISTS", "email already registered") }
		return response.Internal(c, err.Error())
	}
	return response.Created(c, res)
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req loginReq
	if err := c.Bind(&req); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	if err := c.Validate(&req); err != nil { return response.BadRequest(c, "VALIDATION_ERROR", err.Error()) }
	res, err := h.svc.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil { return response.Unauthorized(c, "invalid credentials") }
	return response.OK(c, res)
}

func (h *AuthHandler) Refresh(c echo.Context) error {
	var req refreshReq
	if err := c.Bind(&req); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	res, err := h.svc.RefreshToken(c.Request().Context(), req.RefreshToken)
	if err != nil { return response.Unauthorized(c, "invalid refresh token") }
	return response.OK(c, res)
}

func (h *AuthHandler) Me(c echo.Context) error {
	u, err := h.svc.GetMe(c.Request().Context(), c.Get("user_id").(string))
	if err != nil { return response.NotFound(c, "user not found") }
	return response.OK(c, u)
}

func (h *AuthHandler) UpdateMe(c echo.Context) error {
	var updates map[string]interface{}
	if err := c.Bind(&updates); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	u, err := h.svc.UpdateMe(c.Request().Context(), c.Get("user_id").(string), updates)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, u)
}

func (h *AuthHandler) Logout(c echo.Context) error { return response.OK(c, map[string]bool{"ok": true}) }
