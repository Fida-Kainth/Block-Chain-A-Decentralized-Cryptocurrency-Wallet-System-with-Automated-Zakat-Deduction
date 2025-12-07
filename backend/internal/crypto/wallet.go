package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/crypto/ed25519"
)

// KeyPair represents a cryptographic key pair
type KeyPair struct {
	PublicKey  string
	PrivateKey string
}

// WalletID represents a wallet identifier
type WalletID string

// GenerateKeyPair generates a new Ed25519 key pair
func GenerateKeyPair() (*KeyPair, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	return &KeyPair{
		PublicKey:  hex.EncodeToString(publicKey),
		PrivateKey: hex.EncodeToString(privateKey),
	}, nil
}

// GenerateWalletID generates a wallet ID by hashing the public key
func GenerateWalletID(publicKey string) (WalletID, error) {
	publicKeyBytes, err := hex.DecodeString(publicKey)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(publicKeyBytes)
	walletID := hex.EncodeToString(hash[:])

	return WalletID(walletID), nil
}

// ValidateWalletID validates a wallet ID format
func ValidateWalletID(walletID string) bool {
	// Wallet ID should be 64 characters (32 bytes hex encoded)
	if len(walletID) != 64 {
		return false
	}

	// Check if it's valid hex
	_, err := hex.DecodeString(walletID)
	return err == nil
}

