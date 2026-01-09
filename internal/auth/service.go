package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/yourusername/restaurant-ordering-system/config"
	"github.com/yourusername/restaurant-ordering-system/internal/models"
	"github.com/yourusername/restaurant-ordering-system/pkg/database"
	"github.com/yourusername/restaurant-ordering-system/pkg/utils"
	"github.com/yourusername/restaurant-ordering-system/pkg/whatsapp"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrInvalidOTP     = errors.New("invalid OTP")
	ErrExpiredOTP     = errors.New("OTP has expired")
	ErrOTPNotFound    = errors.New("OTP not found for this phone number")
	ErrTooManyAttempts = errors.New("too many OTP attempts, please request a new OTP")
)

// OTPData stores OTP information
type OTPData struct {
	Code      string
	ExpiresAt time.Time
	Attempts  int
}

// AuthService handles authentication logic
type AuthService struct {
	whatsappClient whatsapp.WhatsAppClient
	otpStore       map[string]*OTPData
	otpMutex       sync.RWMutex
	jwtSecret      string
}

// NewAuthService creates a new authentication service
func NewAuthService(whatsappClient whatsapp.WhatsAppClient, jwtSecret string) *AuthService {
	service := &AuthService{
		whatsappClient: whatsappClient,
		otpStore:       make(map[string]*OTPData),
		jwtSecret:      jwtSecret,
	}

	// Start cleanup goroutine for expired OTPs
	go service.cleanupExpiredOTPs()

	return service
}

// SendOTP generates and sends an OTP to the provided phone number
func (s *AuthService) SendOTP(ctx context.Context, phoneNumber string) error {
	// Validate phone number format
	if !utils.ValidatePhoneNumber(phoneNumber) {
		return fmt.Errorf("invalid phone number format")
	}

	// Normalize phone number
	phoneNumber = utils.NormalizePhoneNumber(phoneNumber)

	// Generate OTP
	otp, err := utils.GenerateOTP()
	if err != nil {
		return fmt.Errorf("failed to generate OTP: %w", err)
	}

	// Store OTP with 5-minute expiration
	s.otpMutex.Lock()
	s.otpStore[phoneNumber] = &OTPData{
		Code:      otp,
		ExpiresAt: time.Now().Add(5 * time.Minute),
		Attempts:  0,
	}
	s.otpMutex.Unlock()

	// Send OTP via WhatsApp
	if err := s.whatsappClient.SendOTP(phoneNumber, otp); err != nil {
		// Remove OTP from store if sending fails
		s.otpMutex.Lock()
		delete(s.otpStore, phoneNumber)
		s.otpMutex.Unlock()
		return fmt.Errorf("failed to send OTP: %w", err)
	}

	log.Printf("OTP sent successfully to %s", phoneNumber)
	return nil
}

// VerifyOTP verifies the OTP and creates/returns user with JWT token
func (s *AuthService) VerifyOTP(ctx context.Context, phoneNumber, code string) (*AuthResponse, error) {
	// Normalize phone number
	phoneNumber = utils.NormalizePhoneNumber(phoneNumber)

	// Retrieve OTP data
	s.otpMutex.Lock()
	otpData, exists := s.otpStore[phoneNumber]
	s.otpMutex.Unlock()

	if !exists {
		return nil, ErrOTPNotFound
	}

	// Check if OTP has expired
	if time.Now().After(otpData.ExpiresAt) {
		s.otpMutex.Lock()
		delete(s.otpStore, phoneNumber)
		s.otpMutex.Unlock()
		return nil, ErrExpiredOTP
	}

	// Check attempt limit
	if otpData.Attempts >= 3 {
		s.otpMutex.Lock()
		delete(s.otpStore, phoneNumber)
		s.otpMutex.Unlock()
		return nil, ErrTooManyAttempts
	}

	// Verify OTP code
	if otpData.Code != code {
		s.otpMutex.Lock()
		otpData.Attempts++
		s.otpMutex.Unlock()
		return nil, ErrInvalidOTP
	}

	// OTP is valid - remove it from store
	s.otpMutex.Lock()
	delete(s.otpStore, phoneNumber)
	s.otpMutex.Unlock()

	// Find or create user
	user, err := s.findOrCreateUser(ctx, phoneNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to find or create user: %w", err)
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.ID, user.PhoneNumber, user.Role, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.PhoneNumber, user.Role, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

// findOrCreateUser finds an existing user or creates a new one
func (s *AuthService) findOrCreateUser(ctx context.Context, phoneNumber string) (*models.User, error) {
	collection := database.GetCollection("users")

	// Try to find existing user
	var user models.User
	err := collection.FindOne(ctx, bson.M{"phone_number": phoneNumber}).Decode(&user)

	if err == nil {
		// User found
		return &user, nil
	}

	if err != mongo.ErrNoDocuments {
		// Database error
		return nil, fmt.Errorf("database error: %w", err)
	}

	// User not found - create new user
	now := time.Now()
	newUser := models.User{
		ID:          primitive.NewObjectID(),
		PhoneNumber: phoneNumber,
		Name:        "", // Will be updated later by user
		Role:        "customer",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err = collection.InsertOne(ctx, newUser)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	log.Printf("New user created with phone: %s", phoneNumber)
	return &newUser, nil
}

// RefreshToken generates a new access token using a valid refresh token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	// Validate refresh token
	claims, err := utils.ValidateToken(refreshToken, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Get user from database to ensure they still exist
	collection := database.GetCollection("users")
	var user models.User
	err = collection.FindOne(ctx, bson.M{"_id": claims.UserID}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	// Generate new access token
	newToken, err := utils.GenerateToken(user.ID, user.PhoneNumber, user.Role, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Generate new refresh token
	newRefreshToken, err := utils.GenerateRefreshToken(user.ID, user.PhoneNumber, user.Role, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &AuthResponse{
		Token:        newToken,
		RefreshToken: newRefreshToken,
		User:         &user,
	}, nil
}

// cleanupExpiredOTPs removes expired OTPs from the store periodically
func (s *AuthService) cleanupExpiredOTPs() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.otpMutex.Lock()
		now := time.Now()
		for phone, otpData := range s.otpStore {
			if now.After(otpData.ExpiresAt) {
				delete(s.otpStore, phone)
				log.Printf("Cleaned up expired OTP for %s", phone)
			}
		}
		s.otpMutex.Unlock()
	}
}

// AuthResponse represents the response after successful authentication
type AuthResponse struct {
	Token        string        `json:"token"`
	RefreshToken string        `json:"refresh_token"`
	User         *models.User  `json:"user"`
}

// Global auth service instance
var authServiceInstance *AuthService

// InitAuthService initializes the global auth service
func InitAuthService() {
	cfg := config.GetConfig()
	whatsappClient := whatsapp.NewMockWhatsAppClient()
	authServiceInstance = NewAuthService(whatsappClient, cfg.JWTSecret)
	log.Println("Auth service initialized")
}

// GetAuthService returns the global auth service instance
func GetAuthService() *AuthService {
	return authServiceInstance
}
