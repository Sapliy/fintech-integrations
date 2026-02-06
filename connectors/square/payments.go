package square

import (
	"context"
	"encoding/json"
	"fmt"
)

// CreatePaymentRequest represents payload for creating a payment.
type CreatePaymentRequest struct {
	SourceID       string `json:"source_id"` // Nonce or token
	IdempotencyKey string `json:"idempotency_key"`
	AmountMoney    Money  `json:"amount_money"`
	CustomerID     string `json:"customer_id,omitempty"`
}

// Money represents an amount of money.
type Money struct {
	Amount   int64  `json:"amount"` // in cents
	Currency string `json:"currency"`
}

// PaymentResponse represents a payment object.
type PaymentResponse struct {
	Payment Payment `json:"payment"`
}

// Payment represents details of a payment.
type Payment struct {
	ID          string `json:"id"`
	CreatedAt   string `json:"created_at"`
	AmountMoney Money  `json:"amount_money"`
	Status      string `json:"status"` // COMPLETED, FAILED, etc.
	SourceType  string `json:"source_type"`
}

// CreatePayment creates a payment in Square.
func (c *Connector) CreatePayment(ctx context.Context, req CreatePaymentRequest) (*PaymentResponse, error) {
	resp, err := c.doRequest(ctx, "POST", "/v2/payments", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("create payment failed: %d", resp.StatusCode)
	}

	var result PaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
