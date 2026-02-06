package square

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Config holds Square configuration.
type Config struct {
	AccessToken   string
	Environment   string // sandbox or production
	WebhookSecret string
}

// Connector handles Square API interactions.
type Connector struct {
	config     Config
	baseURL    string
	httpClient *http.Client
}

// NewConnector creates a new Square connector.
func NewConnector(cfg Config) *Connector {
	baseURL := "https://connect.squareupsandbox.com" // Default to sandbox
	if cfg.Environment == "production" {
		baseURL = "https://connect.squareup.com"
	}

	return &Connector{
		config:  cfg,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// doRequest performs an authenticated request to Square.
func (c *Connector) doRequest(ctx context.Context, method, path string, payload interface{}) (*http.Response, error) {
	var body []byte
	var err error

	if payload != nil {
		body, err = json.Marshal(payload)
		if err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.config.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	// Add idempotency key for POST requests if not present in payload
	// Note: Proper idempotency usually handled in caller, but we can default header if needed
	// Square usually expects it in the body for payments

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GenIdempotencyKey generates a UUID for idempotency.
func GenIdempotencyKey() string {
	return uuid.New().String()
}
