package handler

import (
	"strconv"
	"backend/internal/model"
	"backend/internal/service"
	"backend/pkg/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type PlaceHandler struct{ svc service.PlaceService }

func NewPlaceHandler(s service.PlaceService) *PlaceHandler { return &PlaceHandler{s} }

func (h *PlaceHandler) Search(c echo.Context) error {
	q := c.QueryParam("q")
	lat, _ := strconv.ParseFloat(c.QueryParam("lat"), 64)
	lng, _ := strconv.ParseFloat(c.QueryParam("lng"), 64)
	radius, _ := strconv.ParseFloat(c.QueryParam("radius"), 64)
	if radius == 0 { radius = 5000 }
	places, err := h.svc.Search(c.Request().Context(), q, lat, lng, radius)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, places)
}

func (h *PlaceHandler) GetByID(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	place, err := h.svc.GetByID(c.Request().Context(), id)
	if err != nil { return response.NotFound(c, "place not found") }
	return response.OK(c, place)
}

func (h *PlaceHandler) Create(c echo.Context) error {
	var place model.Place
	if err := c.Bind(&place); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	p, err := h.svc.Create(c.Request().Context(), &place)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.Created(c, p)
}

func (h *PlaceHandler) GetRecommendations(c echo.Context) error {
	lat, _ := strconv.ParseFloat(c.QueryParam("lat"), 64)
	lng, _ := strconv.ParseFloat(c.QueryParam("lng"), 64)
	radius, _ := strconv.ParseFloat(c.QueryParam("radius"), 64)
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if radius == 0 { radius = 10000 }
	places, err := h.svc.GetRecommendations(c.Request().Context(), lat, lng, radius, c.QueryParam("category"), limit)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, places)
}
