package paypal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"net/http"
	"time"
)

// VerifyWebhookRequest represents payload for signature verification API.
type VerifyWebhookRequest struct {
	AuthAlgo         string          `json:"auth_algo"`
	CertURL          string          `json:"cert_url"`
	TransmissionID   string          `json:"transmission_id"`
	TransmissionSig  string          `json:"transmission_sig"`
	TransmissionTime string          `json:"transmission_time"`
	WebhookID        string          `json:"webhook_id"`
	WebhookEvent     json.RawMessage `json:"webhook_event"`
}

// VerificationResponse represents verification result.
type VerificationResponse struct {
	VerificationStatus string `json:"verification_status"` // SUCCESS or FAILURE
}

// VerifyWebhook verifies the authenticity of a webhook using PayPal API.
// Note: We use the API verification endpoint to avoid complex local cert management.
func (c *Connector) VerifyWebhook(ctx context.Context, r *http.Request, rawBody []byte) error {
	token, err := c.GetAccessToken(ctx)
	if err != nil {
		return err
	}

	verifyReq := VerifyWebhookRequest{
		AuthAlgo:         r.Header.Get("Paypal-Auth-Algo"),
		CertURL:          r.Header.Get("Paypal-Cert-Url"),
		TransmissionID:   r.Header.Get("Paypal-Transmission-Id"),
		TransmissionSig:  r.Header.Get("Paypal-Transmission-Sig"),
		TransmissionTime: r.Header.Get("Paypal-Transmission-Time"),
		WebhookID:        c.config.WebhookID,
		WebhookEvent:     rawBody,
	}

	// Sanity check headers
	if verifyReq.TransmissionSig == "" || verifyReq.CertURL == "" {
		return fmt.Errorf("missing webhook headers")
	}

	// Verify timestamp manually for basic replay protection
	ts, err := time.Parse(time.RFC3339, verifyReq.TransmissionTime)
	if err == nil {
		if time.Since(ts) > 10*time.Minute {
			return fmt.Errorf("webhook timestamp too old")
		}
	}

	body, err := json.Marshal(verifyReq)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.config.BaseURL+"/v1/notifications/verify-webhook-signature", bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("verification request failed: %d", resp.StatusCode)
	}

	var result VerificationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	if result.VerificationStatus != "SUCCESS" {
		return fmt.Errorf("webhook verification failed: %s", result.VerificationStatus)
	}

	return nil
}

// WebhookEvent represents a generic PayPal webhook structure.
type WebhookEvent struct {
	ID           string          `json:"id"`
	EventType    string          `json:"event_type"`
	ResourceType string          `json:"resource_type"`
	EventVersion string          `json:"event_version"`
	Summary      string          `json:"summary"`
	Resource     json.RawMessage `json:"resource"`
	Links        []Link          `json:"links"`
}

// Crc32 is just a helper if we needed local verification, but API is safer.
func Crc32(data string) uint32 {
	return crc32.ChecksumIEEE([]byte(data))
}
