package cursor

import (
	"strings"
	"testing"
)

func TestSignedRoundTrip(t *testing.T) {
	c := NewSignedCodec([]byte("super-secret-signing-key-0123456789"))
	in := key{CreatedAt: 1718200000, ID: "u_42"}

	tok, err := c.Encode(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tok, ".") {
		t.Fatalf("expected payload.sig format, got %q", tok)
	}

	var out key
	if err := c.Decode(tok, &out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("round trip mismatch: %+v vs %+v", out, in)
	}
}

func TestSignedTamperPayload(t *testing.T) {
	c := NewSignedCodec([]byte("super-secret-signing-key-0123456789"))
	tok, err := c.Encode(key{CreatedAt: 1, ID: "a"})
	if err != nil {
		t.Fatal(err)
	}

	// Flip a character in the payload half (before the dot).
	b := []byte(tok)
	if b[0] == 'A' {
		b[0] = 'B'
	} else {
		b[0] = 'A'
	}
	tampered := string(b)

	var out key
	if err := c.Decode(tampered, &out); err != ErrTampered {
		t.Fatalf("want ErrTampered, got %v", err)
	}
}

func TestSignedTamperSignature(t *testing.T) {
	c := NewSignedCodec([]byte("super-secret-signing-key-0123456789"))
	tok, err := c.Encode(key{CreatedAt: 1, ID: "a"})
	if err != nil {
		t.Fatal(err)
	}

	b := []byte(tok)
	last := len(b) - 1
	if b[last] == 'A' {
		b[last] = 'B'
	} else {
		b[last] = 'A'
	}

	var out key
	if err := c.Decode(string(b), &out); err != ErrTampered {
		t.Fatalf("want ErrTampered, got %v", err)
	}
}

func TestSignedWrongKeyRejected(t *testing.T) {
	signer := NewSignedCodec([]byte("key-A-key-A-key-A-key-A-key-A-key-A"))
	verifier := NewSignedCodec([]byte("key-B-key-B-key-B-key-B-key-B-key-B"))

	tok, err := signer.Encode(key{CreatedAt: 7, ID: "z"})
	if err != nil {
		t.Fatal(err)
	}
	var out key
	if err := verifier.Decode(tok, &out); err != ErrTampered {
		t.Fatalf("want ErrTampered for wrong key, got %v", err)
	}
}

func TestSignedMalformed(t *testing.T) {
	c := NewSignedCodec([]byte("k"))
	var out key
	if err := c.Decode("no-dot-here", &out); err != ErrInvalidCursor {
		t.Fatalf("want ErrInvalidCursor for missing dot, got %v", err)
	}
	if err := c.Decode("!!!.###", &out); err != ErrInvalidCursor {
		t.Fatalf("want ErrInvalidCursor for bad base64, got %v", err)
	}
}

func TestSignedKeyCopied(t *testing.T) {
	raw := []byte("mutable-key-mutable-key-mutable!!")
	c := NewSignedCodec(raw)
	tok, err := c.Encode(key{CreatedAt: 1, ID: "a"})
	if err != nil {
		t.Fatal(err)
	}
	// Mutate the caller's slice; the codec must be unaffected.
	for i := range raw {
		raw[i] = 0
	}
	var out key
	if err := c.Decode(tok, &out); err != nil {
		t.Fatalf("decode failed after caller mutated key slice: %v", err)
	}
}
