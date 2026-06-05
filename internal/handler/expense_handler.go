package handler

import (
	"backend/internal/model"
	"backend/internal/service"
	"backend/pkg/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ExpenseHandler struct{ svc service.ExpenseService }

func NewExpenseHandler(s service.ExpenseService) *ExpenseHandler { return &ExpenseHandler{s} }

func (h *ExpenseHandler) List(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	expenses, err := h.svc.ListByTrip(c.Request().Context(), tripID)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, expenses)
}

func (h *ExpenseHandler) Create(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	itemID, _ := uuid.Parse(c.Param("itemId"))
	var req struct {
		Title      string              `json:"title" validate:"required"`
		Amount     int64               `json:"amount" validate:"required"`
		Currency   string              `json:"currency"`
		Category   model.ExpenseCategory `json:"category"`
		PaidByID   string              `json:"paid_by_id" validate:"required"`
		SplitType  model.SplitType     `json:"split_type"`
		Notes      string              `json:"notes"`
		ReceiptURL string              `json:"receipt_url"`
	}
	if err := c.Bind(&req); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	if err := c.Validate(&req); err != nil { return response.BadRequest(c, "VALIDATION_ERROR", err.Error()) }
	paidByID, _ := uuid.Parse(req.PaidByID)
	if req.Currency == "" { req.Currency = "TWD" }
	if req.SplitType == "" { req.SplitType = model.SplitEqual }
	exp := &model.Expense{
		ItemID: itemID, TripID: tripID, Title: req.Title, Amount: req.Amount,
		Currency: req.Currency, Category: req.Category, PaidByID: paidByID,
		SplitType: req.SplitType, Notes: req.Notes, ReceiptURL: req.ReceiptURL,
	}
	e, err := h.svc.Create(c.Request().Context(), exp)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.Created(c, e)
}

func (h *ExpenseHandler) Update(c echo.Context) error {
	expID, _ := uuid.Parse(c.Param("expenseId"))
	var updates map[string]interface{}
	if err := c.Bind(&updates); err != nil { return response.BadRequest(c, "INVALID_BODY", err.Error()) }
	e, err := h.svc.Update(c.Request().Context(), expID, updates)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, e)
}

func (h *ExpenseHandler) Delete(c echo.Context) error {
	expID, _ := uuid.Parse(c.Param("expenseId"))
	if err := h.svc.Delete(c.Request().Context(), expID); err != nil {
		return response.Internal(c, err.Error())
	}
	return response.OK(c, map[string]bool{"ok": true})
}

func (h *ExpenseHandler) Summary(c echo.Context) error { return response.OK(c, map[string]string{"status": "not implemented"}) }

func (h *ExpenseHandler) Settlement(c echo.Context) error {
	tripID, _ := uuid.Parse(c.Param("id"))
	entries, err := h.svc.Settlement(c.Request().Context(), tripID)
	if err != nil { return response.Internal(c, err.Error()) }
	return response.OK(c, entries)
}

func (h *ExpenseHandler) SettleSplit(c echo.Context) error {
	splitID, _ := uuid.Parse(c.Param("splitId"))
	if err := h.svc.SettleSplit(c.Request().Context(), splitID); err != nil {
		return response.Internal(c, err.Error())
	}
	return response.OK(c, map[string]bool{"ok": true})
}
