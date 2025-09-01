// Package main
package main

import (
	"database/sql"
	"dynamic-pricing-service/internal/api"
	"dynamic-pricing-service/internal/repository"
	"dynamic-pricing-service/internal/service"

	"github.com/go-redis/redis/v8"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func connectDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/order-db")
	if err != nil {
		return nil, err
	}
	return db, nil
}
func Main() {
	db, err := connectDB()
	if err != nil {
		panic(err)
	}
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	pricingRepo := repository.NewPricingRepository(db)
	pricingPrice := service.NewPricingService(pricingRepo, "http://localhost:8081", rdb)
	pricingHandler := api.NewPricingHandler(pricingPrice)

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(echojwt.JWT([]byte("secret")))

	// Routes
	e.POST("/pricing", pricingHandler.GetPricing)
}
