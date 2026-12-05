package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

const tokenPrefix = "v1:"

var (
	// ErrEmptySecret indicates the encryption secret is empty.
	ErrEmptySecret = errors.New("secretbox: encryption secret must not be empty")
	// ErrInvalidCiphertext indicates malformed or tampered ciphertext.
	ErrInvalidCiphertext = errors.New("secretbox: invalid or tampered ciphertext")
)

// Box encrypts and authenticates sensitive strings using AES-256-GCM.
type Box struct {
	aead cipher.AEAD
}

// NewFromSecret derives a 256-bit key using domain-separated SHA-256 and returns a Box.
func NewFromSecret(secret, purpose string) (*Box, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, ErrEmptySecret
	}
	sum := sha256.Sum256([]byte(purpose + ":" + secret))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// Encrypt encrypts plaintext and returns a versioned base64 string. Empty plaintext returns "".
func (b *Box) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := b.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return tokenPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt verifies and decrypts a versioned ciphertext string. Empty input returns "".
func (b *Box) Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	if !strings.HasPrefix(encoded, tokenPrefix) {
		return "", ErrInvalidCiphertext
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, tokenPrefix))
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	nonceSize := b.aead.NonceSize()
	if len(raw) < nonceSize {
		return "", ErrInvalidCiphertext
	}
	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]
	plain, err := b.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	return string(plain), nil
}
