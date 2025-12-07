package zakat

import (
	"errors"
	"math"
)

var (
	ErrBelowNisab       = errors.New("balance below Nisab threshold")
	ErrInsufficientBalance = errors.New("insufficient balance for Zakat deduction")
)

// Nisab threshold (minimum amount for Zakat eligibility)
// Using gold standard: approximately 87.48 grams of gold
// For simplicity, using a fixed amount (should be configurable)
const NisabThreshold = 1000.0 // Minimum balance in base currency

// ZakatRate is 2.5% (0.025)
const ZakatRate = 0.025

// IsEligible checks if a wallet balance meets the Nisab threshold
func IsEligible(balance float64) bool {
	return balance >= NisabThreshold
}

// CalculateZakat calculates Zakat amount (2.5% of balance)
func CalculateZakat(balance float64) float64 {
	if !IsEligible(balance) {
		return 0.0
	}
	// Round to 2 decimal places
	return math.Round(balance*ZakatRate*100) / 100
}

// GetNisabThreshold returns the current Nisab threshold
func GetNisabThreshold() float64 {
	return NisabThreshold
}

// GetZakatRate returns the Zakat rate
func GetZakatRate() float64 {
	return ZakatRate
}

