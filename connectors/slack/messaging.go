package slack

import (
	"bytes"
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

// Config configures the Slack connector.
type Config struct {
	// BotToken is the Slack bot token (xoxb-xxx).
	BotToken string

	// SigningSecret is used to verify webhook signatures.
	SigningSecret string

	// DefaultChannel is the default channel for sending messages.
	DefaultChannel string
}

// Connector handles Slack API interactions.
type Connector struct {
	config     Config
	httpClient *http.Client
}

// NewConnector creates a new Slack connector.
func NewConnector(cfg Config) *Connector {
	return &Connector{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// MessageRequest represents a message to send.
type MessageRequest struct {
	Channel     string       `json:"channel"`
	Text        string       `json:"text,omitempty"`
	Blocks      []Block      `json:"blocks,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
	ThreadTS    string       `json:"thread_ts,omitempty"`
	Mrkdwn      bool         `json:"mrkdwn,omitempty"`
}

// Block represents a Slack block element.
type Block struct {
	Type     string      `json:"type"`
	Text     *TextObject `json:"text,omitempty"`
	Elements []Element   `json:"elements,omitempty"`
	BlockID  string      `json:"block_id,omitempty"`
}

// TextObject represents text in a block.
type TextObject struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	Emoji bool   `json:"emoji,omitempty"`
}

// Element represents an interactive element.
type Element struct {
	Type     string      `json:"type"`
	Text     *TextObject `json:"text,omitempty"`
	ActionID string      `json:"action_id,omitempty"`
	Value    string      `json:"value,omitempty"`
	Style    string      `json:"style,omitempty"`
}

// Attachment represents a message attachment.
type Attachment struct {
	Color      string  `json:"color,omitempty"`
	Title      string  `json:"title,omitempty"`
	Text       string  `json:"text,omitempty"`
	Fields     []Field `json:"fields,omitempty"`
	Footer     string  `json:"footer,omitempty"`
	FooterIcon string  `json:"footer_icon,omitempty"`
	Ts         int64   `json:"ts,omitempty"`
}

// Field represents an attachment field.
type Field struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// MessageResponse represents the API response for sending a message.
type MessageResponse struct {
	OK        bool   `json:"ok"`
	Channel   string `json:"channel"`
	Timestamp string `json:"ts"`
	Error     string `json:"error,omitempty"`
}

// SendMessage sends a message to a Slack channel.
func (c *Connector) SendMessage(ctx context.Context, req *MessageRequest) (*MessageResponse, error) {
	if req.Channel == "" {
		req.Channel = c.config.DefaultChannel
	}
	if req.Channel == "" {
		return nil, fmt.Errorf("channel is required")
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		"https://slack.com/api/chat.postMessage", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.config.BotToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	var msgResp MessageResponse
	if err := json.Unmarshal(respBody, &msgResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if !msgResp.OK {
		return nil, fmt.Errorf("slack error: %s", msgResp.Error)
	}

	return &msgResp, nil
}

// SendAlert sends an alert message with color indication.
func (c *Connector) SendAlert(ctx context.Context, channel, title, message, severity string) (*MessageResponse, error) {
	color := "#36a64f" // green
	switch severity {
	case "warning":
		color = "#FFA500" // orange
	case "error", "critical":
		color = "#FF0000" // red
	}

	req := &MessageRequest{
		Channel: channel,
		Attachments: []Attachment{
			{
				Color: color,
				Title: title,
				Text:  message,
				Ts:    time.Now().Unix(),
			},
		},
	}

	return c.SendMessage(ctx, req)
}

// SendApprovalRequest sends an approval request with buttons.
func (c *Connector) SendApprovalRequest(ctx context.Context, channel, title, description, approvalID string) (*MessageResponse, error) {
	req := &MessageRequest{
		Channel: channel,
		Blocks: []Block{
			{
				Type: "section",
				Text: &TextObject{
					Type: "mrkdwn",
					Text: fmt.Sprintf("*%s*\n%s", title, description),
				},
			},
			{
				Type: "actions",
				Elements: []Element{
					{
						Type:     "button",
						Text:     &TextObject{Type: "plain_text", Text: "Approve", Emoji: true},
						Style:    "primary",
						ActionID: "approve_" + approvalID,
						Value:    approvalID,
					},
					{
						Type:     "button",
						Text:     &TextObject{Type: "plain_text", Text: "Reject", Emoji: true},
						Style:    "danger",
						ActionID: "reject_" + approvalID,
						Value:    approvalID,
					},
				},
			},
		},
	}

	return c.SendMessage(ctx, req)
}

// InteractionPayload represents an interactive component payload.
type InteractionPayload struct {
	Type        string   `json:"type"`
	User        User     `json:"user"`
	Channel     Channel  `json:"channel"`
	Actions     []Action `json:"actions"`
	ResponseURL string   `json:"response_url"`
	TriggerID   string   `json:"trigger_id"`
}

// User represents a Slack user.
type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Channel represents a Slack channel.
type Channel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Action represents an interactive action.
type Action struct {
	Type     string `json:"type"`
	ActionID string `json:"action_id"`
	Value    string `json:"value"`
}

// VerifySignature verifies a Slack webhook signature.
func (c *Connector) VerifySignature(body []byte, timestamp, signature string) error {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp")
	}

	// Check for replay attacks (5 minutes tolerance)
	if time.Since(time.Unix(ts, 0)) > 5*time.Minute {
		return fmt.Errorf("timestamp too old")
	}

	// Compute signature
	sigBase := fmt.Sprintf("v0:%s:%s", timestamp, string(body))
	mac := hmac.New(sha256.New, []byte(c.config.SigningSecret))
	mac.Write([]byte(sigBase))
	expectedSig := "v0=" + hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(signature), []byte(expectedSig)) {
		return fmt.Errorf("signature verification failed")
	}

	return nil
}

// ParseInteraction parses a Slack interaction payload from an HTTP request.
func (c *Connector) ParseInteraction(r *http.Request) (*InteractionPayload, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	// Verify signature
	timestamp := r.Header.Get("X-Slack-Request-Timestamp")
	signature := r.Header.Get("X-Slack-Signature")

	if err := c.VerifySignature(body, timestamp, signature); err != nil {
		return nil, err
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		// Try parsing as URL-encoded
		values, err := parseURLEncoded(string(body))
		if err != nil {
			return nil, fmt.Errorf("failed to parse form: %w", err)
		}

		payloadStr := values["payload"]
		if payloadStr == "" {
			return nil, fmt.Errorf("missing payload")
		}

		var payload InteractionPayload
		if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
			return nil, fmt.Errorf("failed to parse payload: %w", err)
		}

		return &payload, nil
	}

	payloadStr := r.FormValue("payload")
	if payloadStr == "" {
		return nil, fmt.Errorf("missing payload")
	}

	var payload InteractionPayload
	if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
		return nil, fmt.Errorf("failed to parse payload: %w", err)
	}

	return &payload, nil
}

func parseURLEncoded(s string) (map[string]string, error) {
	result := make(map[string]string)
	parts := strings.Split(s, "&")
	for _, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			key, _ := urlDecode(kv[0])
			value, _ := urlDecode(kv[1])
			result[key] = value
		}
	}
	return result, nil
}

func urlDecode(s string) (string, error) {
	return strings.ReplaceAll(strings.ReplaceAll(s, "+", " "), "%20", " "), nil
}

// ToSapliyEvent converts a Slack interaction to a Sapliy-compatible format.
func (p *InteractionPayload) ToSapliyEvent() map[string]interface{} {
	actions := make([]map[string]string, len(p.Actions))
	for i, a := range p.Actions {
		actions[i] = map[string]string{
			"action_id": a.ActionID,
			"value":     a.Value,
		}
	}

	return map[string]interface{}{
		"source":  "slack",
		"type":    "slack.interaction." + p.Type,
		"user_id": p.User.ID,
		"user":    p.User.Name,
		"channel": p.Channel.ID,
		"actions": actions,
	}
}
