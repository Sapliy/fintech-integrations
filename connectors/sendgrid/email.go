package sendgrid

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Config configures the SendGrid connector.
type Config struct {
	// APIKey is the SendGrid API key.
	APIKey string

	// FromEmail is the default sender email.
	FromEmail string

	// FromName is the default sender name.
	FromName string

	// BaseURL is the SendGrid API base URL (default: https://api.sendgrid.com).
	BaseURL string
}

// Connector handles SendGrid API interactions.
type Connector struct {
	config     Config
	httpClient *http.Client
}

// NewConnector creates a new SendGrid connector.
func NewConnector(cfg Config) *Connector {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.sendgrid.com"
	}

	return &Connector{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// EmailAddress represents an email address with optional name.
type EmailAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// Personalization represents email personalization.
type Personalization struct {
	To            []EmailAddress         `json:"to"`
	Cc            []EmailAddress         `json:"cc,omitempty"`
	Bcc           []EmailAddress         `json:"bcc,omitempty"`
	Subject       string                 `json:"subject,omitempty"`
	Substitutions map[string]string      `json:"substitutions,omitempty"`
	DynamicData   map[string]interface{} `json:"dynamic_template_data,omitempty"`
}

// Content represents email content.
type Content struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// EmailRequest represents an email send request.
type EmailRequest struct {
	Personalizations []Personalization `json:"personalizations"`
	From             EmailAddress      `json:"from"`
	ReplyTo          *EmailAddress     `json:"reply_to,omitempty"`
	Subject          string            `json:"subject,omitempty"`
	Content          []Content         `json:"content,omitempty"`
	TemplateID       string            `json:"template_id,omitempty"`
	Categories       []string          `json:"categories,omitempty"`
}

// SendEmailRequest is a simplified email request.
type SendEmailRequest struct {
	To           string
	ToName       string
	Subject      string
	TextContent  string
	HTMLContent  string
	TemplateID   string
	TemplateData map[string]interface{}
	Categories   []string
}

// SendEmail sends an email using SendGrid.
func (c *Connector) SendEmail(ctx context.Context, req *SendEmailRequest) error {
	if req.To == "" {
		return fmt.Errorf("recipient email is required")
	}

	emailReq := EmailRequest{
		From: EmailAddress{
			Email: c.config.FromEmail,
			Name:  c.config.FromName,
		},
		Personalizations: []Personalization{
			{
				To: []EmailAddress{{Email: req.To, Name: req.ToName}},
			},
		},
		Categories: req.Categories,
	}

	if req.TemplateID != "" {
		emailReq.TemplateID = req.TemplateID
		emailReq.Personalizations[0].DynamicData = req.TemplateData
	} else {
		emailReq.Subject = req.Subject
		if req.TextContent != "" {
			emailReq.Content = append(emailReq.Content, Content{
				Type:  "text/plain",
				Value: req.TextContent,
			})
		}
		if req.HTMLContent != "" {
			emailReq.Content = append(emailReq.Content, Content{
				Type:  "text/html",
				Value: req.HTMLContent,
			})
		}
	}

	return c.sendMail(ctx, &emailReq)
}

// SendBulkEmail sends emails to multiple recipients.
func (c *Connector) SendBulkEmail(ctx context.Context, recipients []EmailAddress, subject, htmlContent string) error {
	emailReq := EmailRequest{
		From: EmailAddress{
			Email: c.config.FromEmail,
			Name:  c.config.FromName,
		},
		Subject: subject,
		Content: []Content{
			{Type: "text/html", Value: htmlContent},
		},
	}

	// Create a personalization for each recipient
	for _, r := range recipients {
		emailReq.Personalizations = append(emailReq.Personalizations, Personalization{
			To: []EmailAddress{r},
		})
	}

	return c.sendMail(ctx, &emailReq)
}

// SendTemplateEmail sends an email using a SendGrid dynamic template.
func (c *Connector) SendTemplateEmail(ctx context.Context, to, templateID string, data map[string]interface{}) error {
	return c.SendEmail(ctx, &SendEmailRequest{
		To:           to,
		TemplateID:   templateID,
		TemplateData: data,
	})
}

func (c *Connector) sendMail(ctx context.Context, req *EmailRequest) error {
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		c.config.BaseURL+"/v3/mail/send", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("sendgrid error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// WebhookEvent represents a SendGrid event webhook.
type WebhookEvent struct {
	Email     string   `json:"email"`
	Event     string   `json:"event"`
	Timestamp int64    `json:"timestamp"`
	SGID      string   `json:"sg_message_id"`
	Category  []string `json:"category"`
	Reason    string   `json:"reason,omitempty"`
	Status    string   `json:"status,omitempty"`
	URL       string   `json:"url,omitempty"`
}

// ParseWebhook parses SendGrid webhook events from an HTTP request.
func (c *Connector) ParseWebhook(r *http.Request) ([]WebhookEvent, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	var events []WebhookEvent
	if err := json.Unmarshal(body, &events); err != nil {
		return nil, fmt.Errorf("failed to parse events: %w", err)
	}

	return events, nil
}

// ToSapliyEvent converts a SendGrid event to a Sapliy-compatible format.
func (e *WebhookEvent) ToSapliyEvent() map[string]interface{} {
	return map[string]interface{}{
		"source":     "sendgrid",
		"type":       "sendgrid.email." + e.Event,
		"email":      e.Email,
		"message_id": e.SGID,
		"timestamp":  time.Unix(e.Timestamp, 0).Format(time.RFC3339),
		"category":   e.Category,
		"reason":     e.Reason,
	}
}

// Common email event types
const (
	EventProcessed   = "processed"
	EventDropped     = "dropped"
	EventDelivered   = "delivered"
	EventDeferred    = "deferred"
	EventBounce      = "bounce"
	EventOpen        = "open"
	EventClick       = "click"
	EventUnsubscribe = "unsubscribe"
	EventSpamReport  = "spamreport"
)
