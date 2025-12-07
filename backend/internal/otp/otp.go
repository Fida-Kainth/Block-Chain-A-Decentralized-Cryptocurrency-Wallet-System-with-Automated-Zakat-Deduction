package otp

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

// OTP represents a one-time password
type OTP struct {
	Code      string
	ExpiresAt time.Time
}

// GenerateOTP generates a 6-digit OTP
func GenerateOTP() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// ValidateOTP checks if an OTP is valid and not expired
func ValidateOTP(code string, otp *OTP) bool {
	if otp == nil {
		return false
	}
	if time.Now().After(otp.ExpiresAt) {
		return false
	}
	return code == otp.Code
}

// NewOTP creates a new OTP with expiration (default 10 minutes)
func NewOTP(code string, expirationMinutes int) *OTP {
	if expirationMinutes == 0 {
		expirationMinutes = 10
	}
	return &OTP{
		Code:      code,
		ExpiresAt: time.Now().Add(time.Duration(expirationMinutes) * time.Minute),
	}
}

