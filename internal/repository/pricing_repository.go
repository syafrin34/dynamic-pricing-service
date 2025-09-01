// Package repository
package repository

import (
	"context"
	"database/sql"
	"dynamic-pricing-service/internal/entity"
	"errors"
	"fmt"
)

type PricingRepository struct {
	db *sql.DB
}

func NewPricingRepository(db *sql.DB) *PricingRepository {
	return &PricingRepository{
		db: db,
	}
}

// Create pricing rule in database

func (p *PricingRepository) CreatePricingRule(ctx context.Context, rule *entity.PricingRule) error {
	query := `INSERT INTO pricing_rules(product_id, product_price, default_markup, default_discount, stock_threshold, markup_increase, discount_reduction)
			VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := p.db.ExecContext(ctx, query, rule.ProductID, rule.ProductPrice, rule.DefaultMarkUp, rule.DefaultDiscount, rule.StockThreshold, rule.MarkupIncrease, rule.DiscountReduction)
	return err
}

// Create pricing rule in database

func (p *PricingRepository) UpdatePricingRule(ctx context.Context, rule *entity.PricingRule) error {
	query := `UPDATE pricing_rules SET product_price = ?, default_markup = ?, default_discount = ?, stock_threshold = ?, markup_increase = ?, discount_reduction = ?`
	_, err := p.db.ExecContext(ctx, query, rule.ProductPrice, rule.DefaultMarkUp, rule.DefaultDiscount, rule.StockThreshold, rule.MarkupIncrease, rule.DiscountReduction)
	return err
}

// Delete Pricing

func (p *PricingRepository) DeletePricingRule(ctx context.Context, productID int) error {
	query := `DELETE FROM pricing_rules WHERE product_id = ?`
	_, err := p.db.ExecContext(ctx, query, productID)
	return err
}

// Get Pricing rule fetches the pricing rule for a spesific product from database

func (p *PricingRepository) GetPricingRule(ctx context.Context, productID int) (*entity.PricingRule, error) {
	query := `SELECT id, product_id, product_price, default_markup, default_discount, stock_threshold, markup_increase, discount_reduction
	FROM pricing_rules WHERE product_id = ?`
	row := p.db.QueryRowContext(ctx, query, productID)
	var rule entity.PricingRule
	err := row.Scan(&rule.ID, &rule.ProductID, &rule.ProductPrice, &rule.DefaultMarkUp, &rule.DefaultDiscount, &rule.StockThreshold, &rule.MarkupIncrease, &rule.DiscountReduction)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("pricing rule not found for product %d", productID)
		}

		return nil, err
	}
	return &rule, nil
}
