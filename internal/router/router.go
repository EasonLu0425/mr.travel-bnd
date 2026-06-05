package router

import (
	"backend/internal/handler"
	"backend/internal/middleware"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/labstack/echo/v4"
)

func Setup(
	e *echo.Echo,
	auth *handler.AuthHandler,
	trip *handler.TripHandler,
	itin *handler.ItineraryHandler,
	place *handler.PlaceHandler,
	exp *handler.ExpenseHandler,
	authMw *middleware.AuthMiddleware,
) {
	e.Use(echomw.Logger(), echomw.Recover())
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
	}))

	api := e.Group("/api/v1")

	// Public
	api.POST("/auth/register", auth.Register)
	api.POST("/auth/login", auth.Login)
	api.POST("/auth/refresh", auth.Refresh)
	api.POST("/auth/logout", auth.Logout)

	api.GET("/places/search", place.Search)
	api.GET("/places/:id", place.GetByID)
	api.GET("/recommendations", place.GetRecommendations)

	// Protected
	p := api.Group("", authMw.JWT())

	p.GET("/auth/me", auth.Me)
	p.PUT("/auth/me", auth.UpdateMe)

	// Trips
	p.GET("/trips", trip.List)
	p.GET("/trips/explore", trip.Explore)
	p.POST("/trips", trip.Create)
	p.GET("/trips/:id", trip.GetByID)
	p.PUT("/trips/:id", trip.Update)
	p.DELETE("/trips/:id", trip.Delete)
	p.POST("/trips/:id/copy", trip.Copy)
	p.PUT("/trips/:id/status", trip.UpdateStatus)

	// Members
	p.GET("/trips/:id/members", trip.ListMembers)
	p.DELETE("/trips/:id/members/:userId", trip.RemoveMember)
	p.PATCH("/trips/:id/members/:userId/role", trip.UpdateMemberRole)
	p.POST("/trips/:id/transfer-ownership", trip.TransferOwnership)
	p.POST("/trips/:id/invitations", trip.CreateInvitation)

	// Days
	p.GET("/trips/:id/days", itin.ListDays)
	p.GET("/trips/:id/days/:dayId", itin.GetDay)
	p.PUT("/trips/:id/days/:dayId", itin.UpdateDay)
	p.GET("/trips/:id/days/:dayId/route", itin.GetRoute)

	// Items
	p.GET("/trips/:id/days/:dayId/items", itin.ListItems)
	p.POST("/trips/:id/days/:dayId/items", itin.AddItem)
	p.PUT("/trips/:id/days/:dayId/items/:itemId", itin.UpdateItem)
	p.DELETE("/trips/:id/days/:dayId/items/:itemId", itin.DeleteItem)
	p.PATCH("/trips/:id/days/:dayId/items/reorder", itin.ReorderItems)
	p.POST("/trips/:id/days/:dayId/items/:itemId/checkin", itin.CheckIn)
	p.POST("/trips/:id/days/:dayId/items/:itemId/review", itin.AddReview)

	// Photos
	p.GET("/trips/:id/days/:dayId/items/:itemId/photos", itin.ListPhotos)
	p.POST("/trips/:id/days/:dayId/items/:itemId/photos", itin.UploadPhoto)
	p.DELETE("/trips/:id/days/:dayId/items/:itemId/photos/:photoId", itin.DeletePhoto)

	// Places (auth)
	p.POST("/places", place.Create)

	// Expenses
	p.GET("/trips/:id/expenses", exp.List)
	p.GET("/trips/:id/expenses/summary", exp.Summary)
	p.GET("/trips/:id/expenses/settlement", exp.Settlement)
	p.POST("/trips/:id/days/:dayId/items/:itemId/expenses", exp.Create)
	p.PUT("/trips/:id/expenses/:expenseId", exp.Update)
	p.DELETE("/trips/:id/expenses/:expenseId", exp.Delete)
	p.PATCH("/trips/:id/expenses/:expenseId/splits/:splitId/settle", exp.SettleSplit)

	e.GET("/health", func(c echo.Context) error { return c.JSON(200, map[string]string{"status": "ok"}) })
}
