package handler

import (
	"backend/internal/service"
	"backend/pkg/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ItineraryHandler struct {
	tripSvc  service.TripService
	placeSvc service.PlaceService
}

func NewItineraryHandler(t service.TripService, p service.PlaceService) *ItineraryHandler {
	return &ItineraryHandler{t, p}
}

func (h *ItineraryHandler) ListDays(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	days, err := h.tripSvc.ListDays(c.Request().Context(), tripID, uid(c))
	if err != nil { return response.Forbidden(c, err.Error()) }
	return response.OK(c, days)
}

func (h *ItineraryHandler) GetDay(c echo.Context) error {
	dayID, _ := uuid.Parse(c.Param("dayId"))
	day, err := h.tripSvc.GetDay(c.Request().Context(), dayID, uid(c))
	if err != nil { return response.NotFound(c, "day not found") }
	return response.OK(c, day)
}

func (h *ItineraryHandler) UpdateDay(c echo.Context) error {
	dayID, _ := uuid.Parse(c.Param("dayId"))
	var updates map[string]interface{}
	if err := c.Bind(&updates); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	day, err := h.tripSvc.UpdateDay(c.Request().Context(), dayID, uid(c), updates)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, day)
}

func (h *ItineraryHandler) ListItems(c echo.Context) error {
	dayID, _ := uuid.Parse(c.Param("dayId"))
	day, err := h.tripSvc.GetDay(c.Request().Context(), dayID, uid(c))
	if err != nil { return response.NotFound(c, "day not found") }
	return response.OK(c, day.Items)
}

func (h *ItineraryHandler) AddItem(c echo.Context) error {
	dayID, _ := uuid.Parse(c.Param("dayId"))
	var req struct {
		PlaceID  string `json:"place_id" validate:"required"`
		Notes    string `json:"notes"`
		Duration int    `json:"duration_minutes"`
	}
	if err := c.Bind(&req); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	placeID, _ := uuid.Parse(req.PlaceID)
	item, err := h.tripSvc.AddItem(c.Request().Context(), dayID, placeID, uid(c), req.Notes, req.Duration)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.Created(c, item)
}

func (h *ItineraryHandler) UpdateItem(c echo.Context) error {
	itemID, _ := uuid.Parse(c.Param("itemId"))
	var updates map[string]interface{}
	if err := c.Bind(&updates); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	item, err := h.tripSvc.UpdateItem(c.Request().Context(), itemID, uid(c), updates)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, item)
}

func (h *ItineraryHandler) DeleteItem(c echo.Context) error {
	itemID, _ := uuid.Parse(c.Param("itemId"))
	if err := h.tripSvc.DeleteItem(c.Request().Context(), itemID, uid(c)); err != nil {
		return response.Internal(c, err.Error())
	}
	return response.OK(c, map[string]bool{"ok": true})
}

func (h *ItineraryHandler) ReorderItems(c echo.Context) error {
	dayID, _ := uuid.Parse(c.Param("dayId"))
	var req []struct {
		ID    string `json:"id"`
		Order int    `json:"order"`
	}
	if err := c.Bind(&req); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	orders := make([]struct{ ID uuid.UUID; Order int }, len(req))
	for i, r := range req { orders[i].ID, _ = uuid.Parse(r.ID); orders[i].Order = r.Order }
	if err := h.tripSvc.ReorderItems(c.Request().Context(), dayID, uid(c), orders); err != nil {
		return response.Internal(c, err.Error())
	}
	return response.OK(c, map[string]bool{"ok": true})
}

func (h *ItineraryHandler) CheckIn(c echo.Context) error {
	itemID, _ := uuid.Parse(c.Param("itemId"))
	item, err := h.tripSvc.CheckIn(c.Request().Context(), itemID, uid(c))
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, item)
}

func (h *ItineraryHandler) AddReview(c echo.Context) error {
	return response.OK(c, map[string]string{"status": "not implemented"})
}

func (h *ItineraryHandler) ListPhotos(c echo.Context) error  { return response.OK(c, []interface{}{}) }
func (h *ItineraryHandler) UploadPhoto(c echo.Context) error { return response.OK(c, map[string]string{"status": "not implemented"}) }
func (h *ItineraryHandler) DeletePhoto(c echo.Context) error { return response.OK(c, map[string]bool{"ok": true}) }
func (h *ItineraryHandler) GetRoute(c echo.Context) error    { return response.OK(c, map[string]string{"status": "not implemented"}) }
