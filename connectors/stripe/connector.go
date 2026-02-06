package stripe

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Config configures the Stripe connector.
type Config struct {
	// APIKey is the Stripe secret key (sk_live_xxx or sk_test_xxx).
	APIKey string

	// WebhookSecret is used to verify webhook signatures.
	WebhookSecret string

	// WebhookTolerance is the maximum age of webhook signatures (default: 5 min).
	WebhookTolerance time.Duration

	// BaseURL is the Stripe API base URL (default: https://api.stripe.com).
	BaseURL string
}

// Connector handles Stripe API interactions and webhooks.
type Connector struct {
	config     Config
	httpClient *http.Client
}

// Event represents a Stripe webhook event.
type Event struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Created    int64           `json:"created"`
	LiveMode   bool            `json:"livemode"`
	Data       EventData       `json:"data"`
	APIVersion string          `json:"api_version"`
	Request    *RequestInfo    `json:"request"`
	RawJSON    json.RawMessage `json:"-"`
}

// EventData contains the event object.
type EventData struct {
	Object        json.RawMessage        `json:"object"`
	PreviousAttrs map[string]interface{} `json:"previous_attributes,omitempty"`
}

// RequestInfo contains request context for the event.
type RequestInfo struct {
	ID             string `json:"id"`
	IdempotencyKey string `json:"idempotency_key"`
}

// NewConnector creates a new Stripe connector.
func NewConnector(cfg Config) *Connector {
	if cfg.WebhookTolerance == 0 {
		cfg.WebhookTolerance = 5 * time.Minute
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.stripe.com"
	}

	return &Connector{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ParseWebhook verifies and parses a Stripe webhook from an HTTP request.
func (c *Connector) ParseWebhook(r *http.Request) (*Event, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read request body: %w", err)
	}

	signature := r.Header.Get("Stripe-Signature")
	if signature == "" {
		return nil, fmt.Errorf("missing Stripe-Signature header")
	}

	// Verify signature
	if err := c.VerifySignature(body, signature); err != nil {
		return nil, err
	}

	// Parse event
	var event Event
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, fmt.Errorf("failed to parse event: %w", err)
	}

	event.RawJSON = body
	return &event, nil
}

// VerifySignature verifies a Stripe webhook signature.
func (c *Connector) VerifySignature(payload []byte, signature string) error {
	// Parse signature header
	parts := strings.Split(signature, ",")
	var timestamp string
	var signatures []string

	for _, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}

		key := strings.TrimSpace(kv[0])
		value := strings.TrimSpace(kv[1])

		switch key {
		case "t":
			timestamp = value
		case "v1":
			signatures = append(signatures, value)
		}
	}

	if timestamp == "" {
		return fmt.Errorf("invalid signature: missing timestamp")
	}

	if len(signatures) == 0 {
		return fmt.Errorf("invalid signature: no v1 signatures found")
	}

	// Check timestamp tolerance
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid signature: cannot parse timestamp")
	}

	eventTime := time.Unix(ts, 0)
	if time.Since(eventTime) > c.config.WebhookTolerance {
		return fmt.Errorf("webhook timestamp too old")
	}

	// Compute expected signature
	signedPayload := fmt.Sprintf("%s.%s", timestamp, string(payload))
	mac := hmac.New(sha256.New, []byte(c.config.WebhookSecret))
	mac.Write([]byte(signedPayload))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	// Check if any signature matches
	for _, sig := range signatures {
		if hmac.Equal([]byte(sig), []byte(expectedSig)) {
			return nil
		}
	}

	return fmt.Errorf("webhook signature verification failed")
}

// WebhookHandler returns an HTTP handler for Stripe webhooks.
func (c *Connector) WebhookHandler(handler func(context.Context, *Event) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		event, err := c.ParseWebhook(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := handler(r.Context(), event); err != nil {
			// Log error but return 200 to prevent Stripe retries for app errors
			// Stripe retries on 5xx, so we return 200 for handled errors
			w.WriteHeader(http.StatusOK)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

// ToSapliyEvent converts a Stripe event to a Sapliy-compatible event format.
func (e *Event) ToSapliyEvent() map[string]interface{} {
	return map[string]interface{}{
		"source":     "stripe",
		"type":       e.Type,
		"id":         e.ID,
		"created_at": time.Unix(e.Created, 0).Format(time.RFC3339),
		"live_mode":  e.LiveMode,
		"data":       e.Data.Object,
	}
}

// Common event type constants
const (
	// Payment events
	EventPaymentIntentSucceeded      = "payment_intent.succeeded"
	EventPaymentIntentFailed         = "payment_intent.payment_failed"
	EventPaymentIntentCanceled       = "payment_intent.canceled"
	EventPaymentIntentRequiresAction = "payment_intent.requires_action"

	// Charge events
	EventChargeSucceeded = "charge.succeeded"
	EventChargeFailed    = "charge.failed"
	EventChargeRefunded  = "charge.refunded"
	EventChargeDisputed  = "charge.dispute.created"

	// Subscription events
	EventSubscriptionCreated  = "customer.subscription.created"
	EventSubscriptionUpdated  = "customer.subscription.updated"
	EventSubscriptionDeleted  = "customer.subscription.deleted"
	EventSubscriptionTrialEnd = "customer.subscription.trial_will_end"

	// Invoice events
	EventInvoicePaid      = "invoice.paid"
	EventInvoiceFailed    = "invoice.payment_failed"
	EventInvoiceUpcoming  = "invoice.upcoming"
	EventInvoiceFinalized = "invoice.finalized"

	// Customer events
	EventCustomerCreated = "customer.created"
	EventCustomerUpdated = "customer.updated"
	EventCustomerDeleted = "customer.deleted"

	// Checkout events
	EventCheckoutCompleted = "checkout.session.completed"
	EventCheckoutExpired   = "checkout.session.expired"
)

// IsPaymentEvent returns true if the event is payment-related.
func (e *Event) IsPaymentEvent() bool {
	return strings.HasPrefix(e.Type, "payment_intent.") ||
		strings.HasPrefix(e.Type, "charge.") ||
		strings.HasPrefix(e.Type, "checkout.")
}

// IsSubscriptionEvent returns true if the event is subscription-related.
func (e *Event) IsSubscriptionEvent() bool {
	return strings.HasPrefix(e.Type, "customer.subscription.") ||
		strings.HasPrefix(e.Type, "invoice.")
}
