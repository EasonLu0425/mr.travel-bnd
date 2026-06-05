package handler

import (
	"time"
	"backend/internal/model"
	"backend/internal/service"
	"backend/pkg/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type TripHandler struct{ svc service.TripService }

func NewTripHandler(s service.TripService) *TripHandler { return &TripHandler{s} }

func uid(c echo.Context) uuid.UUID { id, _ := uuid.Parse(c.Get("user_id").(string)); return id }

type createTripReq struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	Currency    string `json:"currency"`
	StartDate   string `json:"start_date" validate:"required"`
	EndDate     string `json:"end_date" validate:"required"`
}

func (h *TripHandler) List(c echo.Context) error {
	trips, err := h.svc.ListByUser(c.Request().Context(), uid(c))
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, trips)
}

func (h *TripHandler) Create(c echo.Context) error {
	var req createTripReq
	if err := c.Bind(&req); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	if err := c.Validate(&req); err != nil { return response.BadRequest(c, "VALIDATION_ERROR", err.Error()) }
	start, _ := time.Parse("2006-01-02", req.StartDate)
	end, _ := time.Parse("2006-01-02", req.EndDate)
	if req.Currency == "" { req.Currency = "TWD" }
	trip, err := h.svc.Create(c.Request().Context(), uid(c), req.Title, req.Description, req.Currency, start, end)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.Created(c, trip)
}

func (h *TripHandler) GetByID(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	trip, err := h.svc.GetByID(c.Request().Context(), tripID, uid(c))
	if err != nil {
		if err == service.ErrForbidden { return response.Forbidden(c, "access denied") }
		return response.NotFound(c, "trip not found")
	}
	return response.OK(c, trip)
}

func (h *TripHandler) Update(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	var updates map[string]interface{}
	if err := c.Bind(&updates); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	trip, err := h.svc.Update(c.Request().Context(), tripID, uid(c), updates)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, trip)
}

func (h *TripHandler) Delete(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	if err := h.svc.Delete(c.Request().Context(), tripID, uid(c)); err != nil {
		if err == service.ErrForbidden { return response.Forbidden(c, "only owner can delete") }
		return response.Internal(c, err.Error())
	}
	return response.OK(c, map[string]bool{"ok": true})
}

func (h *TripHandler) ListMembers(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	members, err := h.svc.ListMembers(c.Request().Context(), tripID, uid(c))
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, members)
}

func (h *TripHandler) RemoveMember(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	targetID, _ := uuid.Parse(c.Param("userId"))
	if err := h.svc.RemoveMember(c.Request().Context(), tripID, uid(c), targetID); err != nil {
		return response.Forbidden(c, err.Error())
	}
	return response.OK(c, map[string]bool{"ok": true})
}

func (h *TripHandler) CreateInvitation(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	var req struct {
		Email string           `json:"email" validate:"required,email"`
		Role  model.MemberRole `json:"role"`
	}
	if err := c.Bind(&req); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	if req.Role == "" { req.Role = model.RoleViewer }
	inv, err := h.svc.Invite(c.Request().Context(), tripID, uid(c), req.Email, req.Role)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.Created(c, inv)
}

func (h *TripHandler) Copy(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	newTrip, err := h.svc.CopyTrip(c.Request().Context(), tripID, uid(c))
	if err != nil {
		if err == service.ErrNotFound { return response.NotFound(c, "trip not found") }
		return response.Internal(c, err.Error())
	}
	return response.Created(c, newTrip)
}

func (h *TripHandler) Explore(c echo.Context) error {
	trips, err := h.svc.ExploreTrips(c.Request().Context(), uid(c), 20)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, trips)
}
func (h *TripHandler) UpdateStatus(c echo.Context) error { return response.OK(c, map[string]string{"status": "not implemented"}) }
func (h *TripHandler) UpdateMemberRole(c echo.Context) error { return response.OK(c, map[string]string{"status": "not implemented"}) }
func (h *TripHandler) TransferOwnership(c echo.Context) error { return response.OK(c, map[string]string{"status": "not implemented"}) }
