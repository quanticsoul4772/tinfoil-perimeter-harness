// Package e2e holds the end-to-end parts of the harness: the credential detector, the stub upstream
// and the Perimeter binary driver (research.md R-03).
package e2e

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"
)

var base64Token = regexp.MustCompile(`[A-Za-z0-9+/_-]{8,}={0,2}`)

var percentEscape = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)

// percentDecode replaces each %XX escape with its byte and leaves anything else, including a stray "%".
func percentDecode(s string) string {
	return percentEscape.ReplaceAllStringFunc(s, func(m string) string {
		b, _ := hex.DecodeString(m[1:])
		return string(b)
	})
}

var encodings = []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding}

// Found reports whether secret appears in data as written, URL-encoded, hex-encoded (either case),
// base64-encoded, or inside a base64 value such as a basic-auth header (FR-008; decisions.md D-P5-08).
func Found(secret string, data []byte) bool {
	if secret == "" {
		return false
	}
	variants := []string{secret, url.QueryEscape(secret), url.PathEscape(secret),
		hex.EncodeToString([]byte(secret)), strings.ToUpper(hex.EncodeToString([]byte(secret)))}
	for _, e := range encodings {
		variants = append(variants, e.EncodeToString([]byte(secret)))
	}
	for _, v := range variants {
		if bytes.Contains(data, []byte(v)) {
			return true
		}
	}
	if unescaped, err := url.QueryUnescape(string(data)); err == nil && strings.Contains(unescaped, secret) {
		return true
	}
	// Percent-escapes decoded one by one, so a stray "%" elsewhere does not hide an encoded secret.
	if strings.Contains(percentDecode(string(data)), secret) {
		return true
	}
	// Hex in any letter case.
	if bytes.Contains(bytes.ToLower(data), []byte(hex.EncodeToString([]byte(secret)))) {
		return true
	}
	for _, tok := range base64Token.FindAll(data, -1) {
		for _, e := range encodings {
			if decoded, err := e.DecodeString(string(tok)); err == nil && bytes.Contains(decoded, []byte(secret)) {
				return true
			}
		}
	}
	return false
}
