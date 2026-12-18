package hikyak

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

const WebhookSignatureHeader = "X-Hikyak-Signature"

var signaturePattern = regexp.MustCompile("^t=(0|[1-9][0-9]{0,10}),v1=([0-9a-f]{64})$")

type WebhookOptions struct {
	Now       time.Time
	Tolerance time.Duration
}

// VerifyWebhook verifies an inbound or outbound callback using the original body bytes.
// It uses the current time and a five-minute tolerance by default.
func VerifyWebhook(secret string, headers http.Header, body []byte, options WebhookOptions) bool {
	signatures := headers.Values(WebhookSignatureHeader)
	if len(signatures) != 1 || secret == "" || options.Tolerance < 0 {
		return false
	}
	matches := signaturePattern.FindStringSubmatch(signatures[0])
	if matches == nil {
		return false
	}
	stamp, _ := strconv.ParseInt(matches[1], 10, 64)
	now := options.Now
	if now.IsZero() {
		now = time.Now()
	}
	tolerance := options.Tolerance
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}
	skew := time.Unix(now.Unix(), 0).Sub(time.Unix(stamp, 0))
	if skew < -tolerance || skew > tolerance {
		return false
	}
	signature, _ := hex.DecodeString(matches[2])
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(matches[1] + "."))
	mac.Write(body)
	return hmac.Equal(signature, mac.Sum(nil))
}
