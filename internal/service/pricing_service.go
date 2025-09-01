// Package service
package service

import (
	"context"
	"dynamic-pricing-service/internal/entity"
	"dynamic-pricing-service/internal/repository"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-redis/redis/v8"
)

type PricingService struct {
	pricingRepo       *repository.PricingRepository
	productServiceURL string
	rdb               *redis.Client
}

func NewPricingService(pricingRepo *repository.PricingRepository, productServiceURL string, rdb *redis.Client) *PricingService {
	return &PricingService{
		pricingRepo:       pricingRepo,
		productServiceURL: productServiceURL,
		rdb:               rdb,
	}
}

func (p *PricingService) CalculatePricing(ctx context.Context, productID int) (*entity.Pricing, error) {
	// check pricing rule cache
	pricingRuleCacheKey := fmt.Sprintf("pricing_rule:%d", productID)
	pricingRuleCacheData, err := p.rdb.Get(ctx, pricingRuleCacheKey).Result()
	if err != nil {
		return nil, fmt.Errorf("could not fetch pricing rule from cache: %v", err)
	}
	var pricingRule *entity.PricingRule

	if pricingRuleCacheData != "" {
		if err := json.Unmarshal([]byte(pricingRuleCacheData), pricingRule); err != nil {
			return nil, fmt.Errorf("could not unmarshal pricing rule: %v", err)
		}

		return &entity.Pricing{
			ProductID:  productID,
			Markup:     pricingRule.DefaultMarkUp,
			Discount:   pricingRule.DefaultDiscount,
			FinalPrice: pricingRule.ProductPrice * (1 + pricingRule.DefaultMarkUp) * (1 - pricingRule.DefaultDiscount),
		}, nil
	} else {

		// 1. Get the pricing rule for the product
		pricingRule, err = p.pricingRepo.GetPricingRule(ctx, productID)
		if err != nil {
			return nil, fmt.Errorf("could not fetch pricing rule: %v", err)
		}
	}

	// Check product stock
	available, err := p.checkProductStock(ctx, productID)
	if err != nil {
		return nil, err
	}

	// calculate price based in stock
	markup := pricingRule.DefaultMarkUp
	discount := pricingRule.DefaultDiscount

	// if stock is bellow the threshold, apply price adjusment
	if available < pricingRule.StockThreshold {
		markup += pricingRule.MarkupIncrease
		discount -= pricingRule.DiscountReduction
	}

	// calculate the final price
	productPrice := pricingRule.ProductPrice
	finalPrice := productPrice * (1 + markup) * (1 - discount)

	// step return the calculated pricing
	return &entity.Pricing{
		ProductID:  productID,
		Markup:     markup,
		Discount:   discount,
		FinalPrice: finalPrice,
	}, nil

}
func (p *PricingService) checkProductStock(ctx context.Context, productID int) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/products/%d/stock", p.productServiceURL, productID), nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("product not available")
	}
	var stockData map[string]int
	if err := json.NewDecoder(resp.Body).Decode(&stockData); err != nil {
		return 0, err
	}

	availableStock := stockData["stock"]
	return availableStock, nil
}
