package integration

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// SecretVersion is the way new secrets are stored, kept with each so that it can be changed later
const SecretVersion = 2

// keeps the key for these secrets apart from other uses of the same passphrase
const secretKeyInfo = "thunderdome integration secret v2"

// SealSecret encrypts a secret with the current version
func SealSecret(secret thunderdome.ConnectionSecret, passphrase string) (string, error) {
	plaintext, err := json.Marshal(secret)
	if err != nil {
		return "", fmt.Errorf("marshal connection secret: %w", err)
	}
	gcm, err := secretCipher(passphrase)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("connection secret nonce: %w", err)
	}

	return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, plaintext, nil)), nil
}

// OpenSecret decrypts a stored secret of any version
func OpenSecret(stored string, version int, passphrase string) (thunderdome.ConnectionSecret, error) {
	var secret thunderdome.ConnectionSecret
	switch version {
	case 1:
		token, err := db.Decrypt(stored, passphrase)
		secret.Token = token
		return secret, err
	case SecretVersion:
		data, err := base64.StdEncoding.DecodeString(stored)
		if err != nil {
			return secret, fmt.Errorf("decode connection secret: %w", err)
		}
		gcm, err := secretCipher(passphrase)
		if err != nil {
			return secret, err
		}
		if len(data) < gcm.NonceSize() {
			return secret, errors.New("connection secret is too short")
		}
		plaintext, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
		if err != nil {
			return secret, fmt.Errorf("decrypt connection secret: %w", err)
		}
		err = json.Unmarshal(plaintext, &secret)
		return secret, err
	default:
		return secret, fmt.Errorf("unknown connection secret version %d", version)
	}
}

func secretCipher(passphrase string) (cipher.AEAD, error) {
	key, err := hkdf.Key(sha256.New, []byte(passphrase), nil, secretKeyInfo, 32)
	if err != nil {
		return nil, fmt.Errorf("derive connection secret key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("connection secret cipher: %w", err)
	}

	return cipher.NewGCM(block)
}
