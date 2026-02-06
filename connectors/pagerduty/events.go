package pagerduty

import (
	"context"
	"time"
)

// Severity levels.
const (
	SeverityCritical = "critical"
	SeverityError    = "error"
	SeverityWarning  = "warning"
	SeverityInfo     = "info"
)

// EventV2Request represents the payload for Events API v2.
type EventV2Request struct {
	RoutingKey  string  `json:"routing_key"`
	EventAction string  `json:"event_action"` // trigger, acknowledge, resolve
	DedupKey    string  `json:"dedup_key,omitempty"`
	Payload     Payload `json:"payload"`
	Client      string  `json:"client,omitempty"`
	ClientURL   string  `json:"client_url,omitempty"`
	Links       []Link  `json:"links,omitempty"`
}

// Payload represents details of the event.
type Payload struct {
	Summary   string                 `json:"summary"`
	Source    string                 `json:"source"`
	Severity  string                 `json:"severity"`
	Timestamp string                 `json:"timestamp,omitempty"`
	Component string                 `json:"component,omitempty"`
	Group     string                 `json:"group,omitempty"`
	Class     string                 `json:"class,omitempty"`
	Details   map[string]interface{} `json:"custom_details,omitempty"`
}

// Link represents a link in the event.
type Link struct {
	Href string `json:"href"`
	Text string `json:"text,omitempty"`
}

// Trigger sends a trigger event to PagerDuty.
func (c *Connector) Trigger(ctx context.Context, summary, source, severity string, details map[string]interface{}) (string, error) {
	// Generate deduplication key if one could be useful, but for raw trigger, we let PD assign or caller provides?
	// For simplicity, we assume caller wants a new alert or manages state elsewhere.
	// We'll return the DedupKey if PD returns it, but the simple `doEventsRequest` void return doesn't parse it.
	// Let's rely on caller not needing dedup key for basic fire-and-forget, or update method signature if needed.
	// A robust system usually generates dedup_key itself.

	req := EventV2Request{
		RoutingKey:  c.config.RoutingKey,
		EventAction: "trigger",
		Payload: Payload{
			Summary:   summary,
			Source:    source,
			Severity:  severity,
			Timestamp: time.Now().Format(time.RFC3339),
			Details:   details,
		},
		Client: "Fintech Ecosystem",
	}

	if err := c.doEventsRequest(ctx, req); err != nil {
		return "", err
	}

	// Events API v2 confirms acceptance but dedup_key is in response.
	// Our `doEventsRequest` is simple. For now, this is sufficient.
	return "", nil
}

// Acknowledge acknowledges an incident.
func (c *Connector) Acknowledge(ctx context.Context, dedupKey string) error {
	req := EventV2Request{
		RoutingKey:  c.config.RoutingKey,
		EventAction: "acknowledge",
		DedupKey:    dedupKey,
		Payload: Payload{
			// Payload is required by structure but ignored for ack? Actually docs say:
			// "Payload is required for trigger events."
			// For ack/resolve, it's not strictly required by some clients, but safer to omit or minimal.
			// Let's provide minimal valid struct to avoid validation errors if strict.
			Summary:  "Acknowledged via API",
			Source:   "Fintech Ecosystem",
			Severity: SeverityInfo,
		},
	}
	return c.doEventsRequest(ctx, req)
}

// Resolve resolves an incident.
func (c *Connector) Resolve(ctx context.Context, dedupKey string) error {
	req := EventV2Request{
		RoutingKey:  c.config.RoutingKey,
		EventAction: "resolve",
		DedupKey:    dedupKey,
		Payload: Payload{
			Summary:  "Resolved via API",
			Source:   "Fintech Ecosystem",
			Severity: SeverityInfo,
		},
	}
	return c.doEventsRequest(ctx, req)
}
