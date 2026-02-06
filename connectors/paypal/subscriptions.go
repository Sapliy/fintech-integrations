package paypal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Product represents a subscription product.
type Product struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"` // SERVICE, PHYSICAL, DIGITAL
	Category    string `json:"category"`
}

// Plan represents a billing plan.
type Plan struct {
	ID          string        `json:"id,omitempty"`
	ProductID   string        `json:"product_id"`
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	Billing     BillingCycles `json:"billing_cycles"`
}

type BillingCycles []BillingCycle

type BillingCycle struct {
	Frequency     Frequency     `json:"frequency"`
	TenureType    string        `json:"tenure_type"` // REGULAR or TRIAL
	Sequence      int           `json:"sequence"`
	TotalCycles   int           `json:"total_cycles"` // 0 for infinite
	PricingScheme PricingScheme `json:"pricing_scheme"`
}

type Frequency struct {
	IntervalUnit  string `json:"interval_unit"` // DAY, WEEK, MONTH, YEAR
	IntervalCount int    `json:"interval_count"`
}

type PricingScheme struct {
	FixedPrice Amount `json:"fixed_price"`
}

// CreateProduct creates a product for subscription plans.
func (c *Connector) CreateProduct(ctx context.Context, prod Product) (*Product, error) {
	token, err := c.GetAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	body, err := json.Marshal(prod)
	if err != nil {
		return nil, err
	}

	r, err := http.NewRequestWithContext(ctx, "POST", c.config.BaseURL+"/v1/catalogs/products", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("create product failed: %d", resp.StatusCode)
	}

	var result Product
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreatePlan creates a subscription plan.
func (c *Connector) CreatePlan(ctx context.Context, plan Plan) (*Plan, error) {
	token, err := c.GetAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	body, err := json.Marshal(plan)
	if err != nil {
		return nil, err
	}

	r, err := http.NewRequestWithContext(ctx, "POST", c.config.BaseURL+"/v1/billing/plans", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("create plan failed: %d", resp.StatusCode)
	}

	var result Plan
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
