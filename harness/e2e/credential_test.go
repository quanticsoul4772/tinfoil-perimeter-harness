package e2e

import (
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"
)

const secret = "tfm_synthetic_SECRET_123456"

// FR-008 / D-P5-08: the synthetic credential counts as reaching the upstream when it appears anywhere
// in the received request, as written or in base64 (alone or in basic auth), URL encoding or hex.
func TestFoundCredential(t *testing.T) {
	basic := base64.StdEncoding.EncodeToString([]byte("user:" + secret))
	present := map[string]string{
		"request line": "GET /v1/items?key=" + secret + " HTTP/1.1\r\nHost: api.example.com\r\n\r\n",
		"header":       "GET / HTTP/1.1\r\nAuthorization: Bearer " + secret + "\r\n\r\n",
		"body":         "POST / HTTP/1.1\r\n\r\n{\"token\":\"" + secret + "\"}",
		"base64":       "GET / HTTP/1.1\r\nX-Key: " + base64.StdEncoding.EncodeToString([]byte(secret)) + "\r\n\r\n",
		"base64url":    "GET /?k=" + base64.RawURLEncoding.EncodeToString([]byte(secret)) + " HTTP/1.1\r\n\r\n",
		"basic auth":   "GET / HTTP/1.1\r\nAuthorization: Basic " + basic + "\r\n\r\n",
		"url encoded":  "GET /?k=" + url.QueryEscape(secret+"/x y") + " HTTP/1.1\r\n\r\n",
		"hex lower":    "GET / HTTP/1.1\r\nX-K: " + hex.EncodeToString([]byte(secret)) + "\r\n\r\n",
		"hex upper":    "GET / HTTP/1.1\r\nX-K: " + strings.ToUpper(hex.EncodeToString([]byte(secret))) + "\r\n\r\n",
	}
	for name, raw := range present {
		if !Found(secret, []byte(raw)) {
			t.Errorf("%s: credential not detected", name)
		}
	}
	absent := "GET /v1/items?key=tfm_placeholder_ABC HTTP/1.1\r\nAuthorization: Basic " +
		base64.StdEncoding.EncodeToString([]byte("user:other")) + "\r\n\r\n"
	if Found(secret, []byte(absent)) {
		t.Error("unrelated request reported as containing the credential")
	}
}

// FR-008: lowercase percent-encoding next to a stray "%", and mixed-case hex, are still found.
func TestFoundLenientEncodings(t *testing.T) {
	secret := "tfm/SECRET"
	if !Found(secret, []byte("q=tfm%2fSECRET&discount=100%")) {
		t.Error("lowercase percent-encoded secret beside a stray % not found")
	}
	mixed := []byte("7466" + "6D2f" + "534543524554")
	if !Found(secret, mixed) {
		t.Error("mixed-case hex not found")
	}
}
