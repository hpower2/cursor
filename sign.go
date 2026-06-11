package cursor

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
)

// ErrTampered is returned by SignedCodec.Decode when a token's signature does not
// match its payload — i.e. the cursor was forged, truncated, or otherwise altered.
var ErrTampered = errors.New("cursor: signature mismatch")

// SignedCodec encodes and decodes cursors that carry an HMAC-SHA256 signature so
// they cannot be forged or probed by a client. The wire format is:
//
//	base64url( payloadJSON ) "." base64url( hmac-sha256(payloadJSON) )
//
// Both halves use RawURLEncoding, so the whole token is URL-safe and free of
// padding. The key never appears in the token; only a MAC over the payload does.
//
// A SignedCodec is safe for concurrent use: it holds an immutable key and uses no
// shared mutable state.
type SignedCodec struct {
	key []byte
}

// NewSignedCodec returns a codec that signs cursors with the given secret key.
// The key should be at least 32 random bytes; it is copied so later mutation of
// the caller's slice has no effect.
func NewSignedCodec(key []byte) *SignedCodec {
	k := make([]byte, len(key))
	copy(k, key)
	return &SignedCodec{key: k}
}

func (c *SignedCodec) mac(payload []byte) []byte {
	m := hmac.New(sha256.New, c.key)
	m.Write(payload)
	return m.Sum(nil)
}

// Encode serializes v to JSON, appends an HMAC-SHA256 signature, and returns the
// opaque URL-safe token.
func (c *SignedCodec) Encode(v any) (string, error) {
	payload, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sig := c.mac(payload)
	return base64.RawURLEncoding.EncodeToString(payload) + "." +
		base64.RawURLEncoding.EncodeToString(sig), nil
}

// Decode verifies the token's signature against the configured key and, only if
// it matches, unmarshals the payload into v (a pointer).
//
// It returns ErrInvalidCursor when the token is structurally malformed and
// ErrTampered when the structure is valid but the signature does not verify.
// Verification uses hmac.Equal for constant-time comparison.
func (c *SignedCodec) Decode(token string, v any) error {
	dot := -1
	for i := 0; i < len(token); i++ {
		if token[i] == '.' {
			dot = i
			break
		}
	}
	if dot < 0 {
		return ErrInvalidCursor
	}

	payload, err := base64.RawURLEncoding.DecodeString(token[:dot])
	if err != nil {
		return ErrInvalidCursor
	}
	sig, err := base64.RawURLEncoding.DecodeString(token[dot+1:])
	if err != nil {
		return ErrInvalidCursor
	}

	if !hmac.Equal(sig, c.mac(payload)) {
		return ErrTampered
	}
	if err := json.Unmarshal(payload, v); err != nil {
		return ErrInvalidCursor
	}
	return nil
}
