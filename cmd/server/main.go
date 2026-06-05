package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/repository"
	"backend/internal/router"
	"backend/internal/service"
	jwtpkg "backend/pkg/jwt"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

type customValidator struct{ v *validator.Validate }

func (cv *customValidator) Validate(i interface{}) error { return cv.v.Struct(i) }

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	jwtMgr := jwtpkg.NewManager(cfg)

	userRepo := repository.NewUserRepository(db)
	tripRepo := repository.NewTripRepository(db)
	placeRepo := repository.NewPlaceRepository(db)
	expRepo := repository.NewExpenseRepository(db)

	authSvc := service.NewAuthService(userRepo, jwtMgr)
	tripSvc := service.NewTripService(tripRepo)
	osmSvc := service.NewOSMService(cfg)
	placeSvc := service.NewPlaceService(placeRepo, osmSvc)
	expSvc := service.NewExpenseService(expRepo, tripRepo)

	authH := handler.NewAuthHandler(authSvc)
	tripH := handler.NewTripHandler(tripSvc)
	itinH := handler.NewItineraryHandler(tripSvc, placeSvc)
	placeH := handler.NewPlaceHandler(placeSvc)
	expH := handler.NewExpenseHandler(expSvc)
	authMw := middleware.NewAuthMiddleware(jwtMgr)

	e := echo.New()
	e.HideBanner = true
	e.Validator = &customValidator{v: validator.New()}

	router.Setup(e, authH, tripH, itinH, placeH, expH, authMw)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		if err := e.Start(":" + cfg.Port); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = e.Shutdown(shutCtx)
}
