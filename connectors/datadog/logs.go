package datadog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type LogEntry struct {
	Message    string                 `json:"message"`
	DDSource   string                 `json:"ddsource,omitempty"`
	DDTags     string                 `json:"ddtags,omitempty"`
	Hostname   string                 `json:"hostname,omitempty"`
	Service    string                 `json:"service,omitempty"`
	Additional map[string]interface{} `json:"-"` // Handled by custom marshaler if needed, for now ignored
}

// SubmitLogs sends logs to DataDog HTTP Intake.
func (c *Connector) SubmitLogs(ctx context.Context, logs []LogEntry) error {
	// Note: Logs API subdomain is different
	url := fmt.Sprintf("https://http-intake.logs.%s/api/v2/logs", c.config.Site)

	// We override doRequest logic slightly for the different endpoint
	// or just reuse httpClient logic manually here
	return c.postLogs(ctx, url, logs)
}

func (c *Connector) postLogs(ctx context.Context, url string, logs []LogEntry) error {
	body, err := json.Marshal(logs)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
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
		return fmt.Errorf("datadog logs failed: %d", resp.StatusCode)
	}

	return nil
}
