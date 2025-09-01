// Package api
package api

import (
	"dynamic-pricing-service/internal/service"

	"github.com/labstack/echo/v4"
)

type PricingHandler struct {
	pricingService *service.PricingService
}

func NewPricingHandler(pricingService *service.PricingService) *PricingHandler {
	return &PricingHandler{
		pricingService: pricingService,
	}
}

func (p *PricingHandler) GetPricing(c echo.Context) error {
	// get the product id quantity from the request
	var pricingRequest struct {
		ProductID int `json:"product_id"`
	}
	if err := c.Bind(&pricingRequest); err != nil {
		return c.JSON(400, map[string]string{"error": "invalid request payload"})
	}

	// calculate the pricing
	pricing, err := p.pricingService.CalculatePricing(c.Request().Context(), pricingRequest.ProductID)
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	// return the pricing
	return c.JSON(200, pricing)
}
