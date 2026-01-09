package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
)

// GenerateOTP generates a 6-digit OTP
func GenerateOTP() (string, error) {
	// Generate a random 6-digit number
	max := big.NewInt(999999)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}

	// Ensure it's always 6 digits (pad with leading zeros if needed)
	otp := fmt.Sprintf("%06d", n.Int64())
	return otp, nil
}

// ValidatePhoneNumber validates a phone number format
// Accepts formats like: +1234567890, +91234567890, etc.
func ValidatePhoneNumber(phone string) bool {
	// Basic validation: should start with + and have 10-15 digits
	phoneRegex := regexp.MustCompile(`^\+[1-9]\d{9,14}$`)
	return phoneRegex.MatchString(phone)
}

// NormalizePhoneNumber normalizes a phone number by removing spaces and dashes
func NormalizePhoneNumber(phone string) string {
	// Remove spaces, dashes, and parentheses
	re := regexp.MustCompile(`[\s\-\(\)]`)
	normalized := re.ReplaceAllString(phone, "")

	// Ensure it starts with +
	if len(normalized) > 0 && normalized[0] != '+' {
		normalized = "+" + normalized
	}

	return normalized
}

// GenerateOrderNumber generates a unique order number
func GenerateOrderNumber() string {
	// Format: ORD-YYYYMMDD-XXXXXX (where X is random)
	now := fmt.Sprintf("%d", 0) // Placeholder for timestamp
	randomPart, _ := rand.Int(rand.Reader, big.NewInt(999999))
	return fmt.Sprintf("ORD-%s-%06d", now, randomPart.Int64())
}
