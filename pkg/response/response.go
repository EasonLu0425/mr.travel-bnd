package response

import (
	"net/http"
	"github.com/labstack/echo/v4"
)

type R struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   *Err        `json:"error"`
	Meta    *Meta       `json:"meta,omitempty"`
}
type Err struct{ Code, Message string }
type Meta struct{ Total int64; Page, Limit int }

func OK(c echo.Context, d interface{}) error { return c.JSON(200, R{Success: true, Data: d}) }
func Created(c echo.Context, d interface{}) error { return c.JSON(201, R{Success: true, Data: d}) }
func Pages(c echo.Context, d interface{}, total int64, page, limit int) error {
	return c.JSON(200, R{Success: true, Data: d, Meta: &Meta{total, page, limit}})
}
func BadRequest(c echo.Context, code, msg string) error {
	return c.JSON(http.StatusBadRequest, R{Error: &Err{code, msg}})
}
func Unauthorized(c echo.Context, msg string) error {
	return c.JSON(http.StatusUnauthorized, R{Error: &Err{"UNAUTHORIZED", msg}})
}
func Forbidden(c echo.Context, msg string) error {
	return c.JSON(http.StatusForbidden, R{Error: &Err{"FORBIDDEN", msg}})
}
func NotFound(c echo.Context, msg string) error {
	return c.JSON(http.StatusNotFound, R{Error: &Err{"NOT_FOUND", msg}})
}
func Internal(c echo.Context, msg string) error {
	return c.JSON(http.StatusInternalServerError, R{Error: &Err{"INTERNAL_ERROR", msg}})
}
func Conflict(c echo.Context, code, msg string) error {
	return c.JSON(http.StatusConflict, R{Error: &Err{code, msg}})
}
