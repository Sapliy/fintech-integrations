package twilio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config configures the Twilio connector.
type Config struct {
	// AccountSID is the Twilio account SID.
	AccountSID string

	// AuthToken is the Twilio auth token.
	AuthToken string

	// FromNumber is the default sender phone number.
	FromNumber string

	// BaseURL is the Twilio API base URL (default: https://api.twilio.com).
	BaseURL string

	// MessagingServiceSID is optional, for Messaging Services.
	MessagingServiceSID string
}

// Connector handles Twilio API interactions.
type Connector struct {
	config     Config
	httpClient *http.Client
}

// NewConnector creates a new Twilio connector.
func NewConnector(cfg Config) *Connector {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.twilio.com"
	}

	return &Connector{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SendSMSRequest represents an SMS send request.
type SendSMSRequest struct {
	To   string
	Body string
	From string // Optional, uses default if not set
}

// Message represents a Twilio message.
type Message struct {
	SID          string `json:"sid"`
	AccountSID   string `json:"account_sid"`
	To           string `json:"to"`
	From         string `json:"from"`
	Body         string `json:"body"`
	Status       string `json:"status"`
	Direction    string `json:"direction"`
	ErrorCode    *int   `json:"error_code"`
	ErrorMessage string `json:"error_message"`
	DateCreated  string `json:"date_created"`
	DateSent     string `json:"date_sent"`
}

// SendSMS sends an SMS message.
func (c *Connector) SendSMS(ctx context.Context, req *SendSMSRequest) (*Message, error) {
	if req.To == "" {
		return nil, fmt.Errorf("recipient phone number is required")
	}
	if req.Body == "" {
		return nil, fmt.Errorf("message body is required")
	}

	from := req.From
	if from == "" {
		from = c.config.FromNumber
	}
	if from == "" && c.config.MessagingServiceSID == "" {
		return nil, fmt.Errorf("sender phone number or messaging service SID is required")
	}

	data := url.Values{}
	data.Set("To", req.To)
	data.Set("Body", req.Body)

	if c.config.MessagingServiceSID != "" {
		data.Set("MessagingServiceSid", c.config.MessagingServiceSID)
	} else {
		data.Set("From", from)
	}

	apiURL := fmt.Sprintf("%s/2010-04-01/Accounts/%s/Messages.json",
		c.config.BaseURL, c.config.AccountSID)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.SetBasicAuth(c.config.AccountSID, c.config.AuthToken)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		var twilioErr TwilioError
		if err := json.Unmarshal(body, &twilioErr); err == nil && twilioErr.Message != "" {
			return nil, fmt.Errorf("twilio error (%d): %s", twilioErr.Code, twilioErr.Message)
		}
		return nil, fmt.Errorf("twilio API error: status %d", resp.StatusCode)
	}

	var msg Message
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &msg, nil
}

// GetMessage retrieves a message by SID.
func (c *Connector) GetMessage(ctx context.Context, sid string) (*Message, error) {
	apiURL := fmt.Sprintf("%s/2010-04-01/Accounts/%s/Messages/%s.json",
		c.config.BaseURL, c.config.AccountSID, sid)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.SetBasicAuth(c.config.AccountSID, c.config.AuthToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("twilio API error: status %d", resp.StatusCode)
	}

	var msg Message
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &msg, nil
}

// TwilioError represents a Twilio API error.
type TwilioError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

// WebhookEvent represents an incoming Twilio webhook.
type WebhookEvent struct {
	MessageSID    string `json:"MessageSid"`
	AccountSID    string `json:"AccountSid"`
	From          string `json:"From"`
	To            string `json:"To"`
	Body          string `json:"Body"`
	NumMedia      string `json:"NumMedia"`
	MessageStatus string `json:"MessageStatus"`
}

// ParseWebhook parses a Twilio webhook from an HTTP request.
func (c *Connector) ParseWebhook(r *http.Request) (*WebhookEvent, error) {
	if err := r.ParseForm(); err != nil {
		return nil, fmt.Errorf("failed to parse form: %w", err)
	}

	event := &WebhookEvent{
		MessageSID:    r.FormValue("MessageSid"),
		AccountSID:    r.FormValue("AccountSid"),
		From:          r.FormValue("From"),
		To:            r.FormValue("To"),
		Body:          r.FormValue("Body"),
		NumMedia:      r.FormValue("NumMedia"),
		MessageStatus: r.FormValue("MessageStatus"),
	}

	return event, nil
}

// ToSapliyEvent converts a Twilio event to a Sapliy-compatible format.
func (e *WebhookEvent) ToSapliyEvent() map[string]interface{} {
	eventType := "twilio.message.received"
	if e.MessageStatus != "" {
		eventType = "twilio.message.status." + e.MessageStatus
	}

	return map[string]interface{}{
		"source":      "twilio",
		"type":        eventType,
		"message_sid": e.MessageSID,
		"from":        e.From,
		"to":          e.To,
		"body":        e.Body,
	}
}
