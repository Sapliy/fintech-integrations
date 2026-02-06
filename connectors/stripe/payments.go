package stripe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// PaymentIntentRequest represents a payment intent creation request.
type PaymentIntentRequest struct {
	Amount             int64             `json:"amount"`
	Currency           string            `json:"currency"`
	PaymentMethodTypes []string          `json:"payment_method_types,omitempty"`
	Description        string            `json:"description,omitempty"`
	Metadata           map[string]string `json:"metadata,omitempty"`
	CaptureMethod      string            `json:"capture_method,omitempty"`
	Customer           string            `json:"customer,omitempty"`
	ReceiptEmail       string            `json:"receipt_email,omitempty"`
}

// PaymentIntent represents a Stripe payment intent.
type PaymentIntent struct {
	ID                 string            `json:"id"`
	Object             string            `json:"object"`
	Amount             int64             `json:"amount"`
	AmountReceived     int64             `json:"amount_received"`
	Currency           string            `json:"currency"`
	Status             string            `json:"status"`
	ClientSecret       string            `json:"client_secret"`
	PaymentMethodTypes []string          `json:"payment_method_types"`
	Description        string            `json:"description"`
	Metadata           map[string]string `json:"metadata"`
	Created            int64             `json:"created"`
	LiveMode           bool              `json:"livemode"`
}

// CreatePaymentIntent creates a new payment intent.
func (c *Connector) CreatePaymentIntent(ctx context.Context, req *PaymentIntentRequest) (*PaymentIntent, error) {
	if req.Currency == "" {
		return nil, fmt.Errorf("currency is required")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}

	// Build form data
	data := url.Values{}
	data.Set("amount", fmt.Sprintf("%d", req.Amount))
	data.Set("currency", strings.ToLower(req.Currency))

	if len(req.PaymentMethodTypes) > 0 {
		for _, pmt := range req.PaymentMethodTypes {
			data.Add("payment_method_types[]", pmt)
		}
	}

	if req.Description != "" {
		data.Set("description", req.Description)
	}

	if req.CaptureMethod != "" {
		data.Set("capture_method", req.CaptureMethod)
	}

	if req.Customer != "" {
		data.Set("customer", req.Customer)
	}

	if req.ReceiptEmail != "" {
		data.Set("receipt_email", req.ReceiptEmail)
	}

	for k, v := range req.Metadata {
		data.Set(fmt.Sprintf("metadata[%s]", k), v)
	}

	// Make API request
	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		c.config.BaseURL+"/v1/payment_intents", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		var stripeErr StripeError
		if err := json.Unmarshal(body, &stripeErr); err == nil && stripeErr.Error.Message != "" {
			return nil, fmt.Errorf("stripe error: %s", stripeErr.Error.Message)
		}
		return nil, fmt.Errorf("stripe API error: status %d", resp.StatusCode)
	}

	var intent PaymentIntent
	if err := json.Unmarshal(body, &intent); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &intent, nil
}

// GetPaymentIntent retrieves a payment intent by ID.
func (c *Connector) GetPaymentIntent(ctx context.Context, id string) (*PaymentIntent, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET",
		c.config.BaseURL+"/v1/payment_intents/"+id, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stripe API error: status %d", resp.StatusCode)
	}

	var intent PaymentIntent
	if err := json.Unmarshal(body, &intent); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &intent, nil
}

// CapturePaymentIntent captures a payment intent that was created with capture_method=manual.
func (c *Connector) CapturePaymentIntent(ctx context.Context, id string, amount *int64) (*PaymentIntent, error) {
	data := url.Values{}
	if amount != nil {
		data.Set("amount_to_capture", fmt.Sprintf("%d", *amount))
	}

	var body io.Reader
	if len(data) > 0 {
		body = strings.NewReader(data.Encode())
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		c.config.BaseURL+"/v1/payment_intents/"+id+"/capture", body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(httpReq)
	if body != nil {
		httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stripe API error: status %d", resp.StatusCode)
	}

	var intent PaymentIntent
	if err := json.Unmarshal(respBody, &intent); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &intent, nil
}

// CancelPaymentIntent cancels a payment intent.
func (c *Connector) CancelPaymentIntent(ctx context.Context, id, reason string) (*PaymentIntent, error) {
	data := url.Values{}
	if reason != "" {
		data.Set("cancellation_reason", reason)
	}

	var body io.Reader
	if len(data) > 0 {
		body = strings.NewReader(data.Encode())
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		c.config.BaseURL+"/v1/payment_intents/"+id+"/cancel", body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(httpReq)
	if body != nil {
		httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stripe API error: status %d", resp.StatusCode)
	}

	var intent PaymentIntent
	if err := json.Unmarshal(respBody, &intent); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &intent, nil
}

// RefundRequest represents a refund creation request.
type RefundRequest struct {
	PaymentIntent string `json:"payment_intent"`
	Amount        int64  `json:"amount,omitempty"`
	Reason        string `json:"reason,omitempty"`
}

// Refund represents a Stripe refund.
type Refund struct {
	ID            string `json:"id"`
	Object        string `json:"object"`
	Amount        int64  `json:"amount"`
	PaymentIntent string `json:"payment_intent"`
	Status        string `json:"status"`
	Reason        string `json:"reason"`
	Created       int64  `json:"created"`
}

// CreateRefund creates a refund for a payment intent.
func (c *Connector) CreateRefund(ctx context.Context, req *RefundRequest) (*Refund, error) {
	data := url.Values{}
	data.Set("payment_intent", req.PaymentIntent)

	if req.Amount > 0 {
		data.Set("amount", fmt.Sprintf("%d", req.Amount))
	}

	if req.Reason != "" {
		data.Set("reason", req.Reason)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		c.config.BaseURL+"/v1/refunds", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	c.setHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stripe API error: status %d", resp.StatusCode)
	}

	var refund Refund
	if err := json.Unmarshal(body, &refund); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &refund, nil
}

// StripeError represents a Stripe API error.
type StripeError struct {
	Error struct {
		Type    string `json:"type"`
		Code    string `json:"code"`
		Message string `json:"message"`
		Param   string `json:"param"`
	} `json:"error"`
}

func (c *Connector) setHeaders(req *http.Request) {
	req.SetBasicAuth(c.config.APIKey, "")
	req.Header.Set("Stripe-Version", "2023-10-16")
	req.Header.Set("User-Agent", "Sapliy-Fintech/1.0")
}

// Unused but satisfies potential interface
var _ = bytes.Buffer{}
