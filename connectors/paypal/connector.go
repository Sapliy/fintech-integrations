package paypal

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Config holds PayPal configuration.
type Config struct {
	ClientID  string
	Secret    string
	BaseURL   string // Sandbox: https://api-m.sandbox.paypal.com, Live: https://api-m.paypal.com
	WebhookID string
}

// Connector handles PayPal API interactions.
type Connector struct {
	config     Config
	httpClient *http.Client
	token      *AuthToken
	mu         sync.RWMutex
}

// AuthToken represents the OAuth2 token response.
type AuthToken struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	AppID       string    `json:"app_id"`
	ExpiresIn   int       `json:"expires_in"`
	Nonce       string    `json:"nonce"`
	Expiry      time.Time `json:"-"`
}

// NewConnector creates a new PayPal connector.
func NewConnector(cfg Config) *Connector {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api-m.sandbox.paypal.com"
	}
	return &Connector{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetAccessToken returns a valid access token, refreshing if necessary.
func (c *Connector) GetAccessToken(ctx context.Context) (string, error) {
	c.mu.RLock()
	if c.token != nil && time.Now().Before(c.token.Expiry) {
		token := c.token.AccessToken
		c.mu.RUnlock()
		return token, nil
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	// Double check after lock
	if c.token != nil && time.Now().Before(c.token.Expiry) {
		return c.token.AccessToken, nil
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.config.BaseURL+"/v1/oauth2/token", bytes.NewBufferString("grant_type=client_credentials"))
	if err != nil {
		return "", err
	}

	auth := base64.StdEncoding.EncodeToString([]byte(c.config.ClientID + ":" + c.config.Secret))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("auth failed: %s", string(body))
	}

	var token AuthToken
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return "", err
	}

	// Set expiry with 10s buffer
	token.Expiry = time.Now().Add(time.Duration(token.ExpiresIn)*time.Second - 10*time.Second)
	c.token = &token

	return token.AccessToken, nil
}
