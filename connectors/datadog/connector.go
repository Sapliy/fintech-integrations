package datadog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Config struct {
	APIKey string
	Site   string // e.g. "datadoghq.com" or "datadoghq.eu"
}

type Connector struct {
	config     Config
	httpClient *http.Client
	baseURL    string
}

func NewConnector(cfg Config) *Connector {
	if cfg.Site == "" {
		cfg.Site = "datadoghq.com"
	}
	return &Connector{
		config:  cfg,
		baseURL: fmt.Sprintf("https://api.%s/api", cfg.Site),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Connector) doRequest(ctx context.Context, method, path string, payload interface{}) error {
	var body []byte
	var err error
	if payload != nil {
		body, err = json.Marshal(payload)
		if err != nil {
			return err
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("DD-API-KEY", c.config.APIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("datadog request failed: %d", resp.StatusCode)
	}

	return nil
}
