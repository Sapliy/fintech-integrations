package pagerduty

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
)

// VerifyWebhookSignature verifies PagerDuty webhook v3 signatures.
func VerifyWebhookSignature(secret string, r *http.Request, body []byte) error {
	signatures := r.Header.Get("X-PagerDuty-Signature")
	if signatures == "" {
		return fmt.Errorf("missing signature header")
	}

	// PagerDuty sends "v1=signature,v1=signature2"
	// v3 webhooks use HMAC-SHA256

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	sigList := strings.Split(signatures, ",")
	for _, sig := range sigList {
		parts := strings.Split(sig, "=")
		if len(parts) != 2 {
			continue
		}

		// Expected version prefix usually "v1" for generic webhooks?
		// Actually PagerDuty v3 webhooks usage "v1=..." format for signatures.
		if parts[0] == "v1" {
			if hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
				return nil
			}
		}
	}

	return fmt.Errorf("signature verification failed")
}
