package secretbox

import (
	"errors"
	"testing"
)

func TestSecretBoxRoundTrip(t *testing.T) {
	box, err := NewFromSecret("super-secret-value", "extension-token-v1")
	if err != nil {
		t.Fatalf("NewFromSecret failed: %v", err)
	}

	emptyEnc, err := box.Encrypt("")
	if err != nil || emptyEnc != "" {
		t.Fatalf("expected empty roundtrip, got (%q, %v)", emptyEnc, err)
	}

	c1, err := box.Encrypt("ghp_abc123456")
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	c2, err := box.Encrypt("ghp_abc123456")
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if c1 == c2 {
		t.Fatalf("expected unique random nonce per encryption")
	}

	plain, err := box.Decrypt(c1)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if plain != "ghp_abc123456" {
		t.Fatalf("got %q, want %q", plain, "ghp_abc123456")
	}
}

func TestSecretBoxRejectsTamperingAndWrongKey(t *testing.T) {
	boxA, _ := NewFromSecret("secret-a", "purpose")
	boxB, _ := NewFromSecret("secret-b", "purpose")
	boxDiffPurpose, _ := NewFromSecret("secret-a", "other-purpose")

	enc, err := boxA.Encrypt("token-value")
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	if _, err := boxB.Decrypt(enc); !errors.Is(err, ErrInvalidCiphertext) {
		t.Fatalf("expected ErrInvalidCiphertext for wrong secret, got %v", err)
	}
	if _, err := boxDiffPurpose.Decrypt(enc); !errors.Is(err, ErrInvalidCiphertext) {
		t.Fatalf("expected ErrInvalidCiphertext for wrong purpose, got %v", err)
	}

	tampered := enc[:len(enc)-2] + "XX"
	if _, err := boxA.Decrypt(tampered); !errors.Is(err, ErrInvalidCiphertext) {
		t.Fatalf("expected ErrInvalidCiphertext for tampered payload, got %v", err)
	}
	if _, err := boxA.Decrypt("not-prefixed"); !errors.Is(err, ErrInvalidCiphertext) {
		t.Fatalf("expected ErrInvalidCiphertext for missing prefix, got %v", err)
	}
}

func TestNewFromSecretRejectsEmpty(t *testing.T) {
	if _, err := NewFromSecret("   ", "purpose"); !errors.Is(err, ErrEmptySecret) {
		t.Fatalf("expected ErrEmptySecret, got %v", err)
	}
}
