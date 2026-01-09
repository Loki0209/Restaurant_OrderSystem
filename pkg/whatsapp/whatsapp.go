package whatsapp

import (
	"fmt"
	"log"
)

// WhatsAppClient interface for sending messages
type WhatsAppClient interface {
	SendOTP(phoneNumber, otp string) error
}

// MockWhatsAppClient is a mock implementation for testing
type MockWhatsAppClient struct{}

// NewMockWhatsAppClient creates a new mock WhatsApp client
func NewMockWhatsAppClient() *MockWhatsAppClient {
	return &MockWhatsAppClient{}
}

// SendOTP sends an OTP via WhatsApp (mock implementation)
func (c *MockWhatsAppClient) SendOTP(phoneNumber, otp string) error {
	// Mock implementation - just print to console
	log.Printf("📱 [WhatsApp Mock] Sending OTP to %s", phoneNumber)
	log.Printf("📱 [WhatsApp Mock] Your OTP is: %s", otp)
	log.Printf("📱 [WhatsApp Mock] This OTP will expire in 5 minutes")

	// In production, this would use Twilio WhatsApp API:
	// twilioClient.Messages.Create(&twilio.CreateMessageRequest{
	//     From: "whatsapp:+14155238886",
	//     To:   "whatsapp:" + phoneNumber,
	//     Body: fmt.Sprintf("Your restaurant ordering OTP is: %s. Valid for 5 minutes.", otp),
	// })

	return nil
}

// TwilioWhatsAppClient is a Twilio-based WhatsApp client (placeholder for future implementation)
type TwilioWhatsAppClient struct {
	AccountSID string
	AuthToken  string
	FromNumber string
}

// NewTwilioWhatsAppClient creates a new Twilio WhatsApp client
func NewTwilioWhatsAppClient(accountSID, authToken, fromNumber string) *TwilioWhatsAppClient {
	return &TwilioWhatsAppClient{
		AccountSID: accountSID,
		AuthToken:  authToken,
		FromNumber: fromNumber,
	}
}

// SendOTP sends an OTP via Twilio WhatsApp (placeholder implementation)
func (c *TwilioWhatsAppClient) SendOTP(phoneNumber, otp string) error {
	// TODO: Implement Twilio WhatsApp API integration
	// For now, fall back to mock
	log.Printf("📱 [Twilio WhatsApp] Would send OTP to %s: %s", phoneNumber, otp)
	return fmt.Errorf("twilio integration not yet implemented")
}

// FormatMessage formats the OTP message
func FormatMessage(otp string) string {
	return fmt.Sprintf("Your Restaurant Ordering System OTP is: %s\n\nThis OTP will expire in 5 minutes. Do not share this code with anyone.", otp)
}
