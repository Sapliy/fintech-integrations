package pagerduty

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Config holds PagerDuty configuration.
type Config struct {
	// RoutingKey is the Integration Key for the service.
	RoutingKey string
	// AuthToken is the API token (optional, for REST API access if needed).
	AuthToken string
}

// Connector handles PagerDuty interactions.
type Connector struct {
	config     Config
	httpClient *http.Client
}

// NewConnector creates a new PagerDuty connector.
func NewConnector(cfg Config) *Connector {
	return &Connector{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// APIError represents a PagerDuty API error.
type APIError struct {
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Errors  []string `json:"errors"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("pagerduty: %s (%s)", e.Message, e.Status)
}

// doEventsRequest performs a request to the Events API v2.
func (c *Connector) doEventsRequest(ctx context.Context, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://events.pagerduty.com/v2/enqueue", bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var apiErr APIError
		if err := json.NewDecoder(resp.Body).Decode(&apiErr); err == nil {
			return &apiErr
		}
		return fmt.Errorf("pagerduty request failed: %d", resp.StatusCode)
	}

	return nil
}
