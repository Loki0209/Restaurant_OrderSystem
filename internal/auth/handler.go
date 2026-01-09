package auth

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/restaurant-ordering-system/pkg/utils"
)

// SendOTPRequest represents the request to send OTP
type SendOTPRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
}

// VerifyOTPRequest represents the request to verify OTP
type VerifyOTPRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	OTP         string `json:"otp" binding:"required,len=6"`
}

// RefreshTokenRequest represents the request to refresh token
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// SendOTPHandler handles the send OTP request
func SendOTPHandler(c *gin.Context) {
	var req SendOTPRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Validate phone number format
	if !utils.ValidatePhoneNumber(req.PhoneNumber) {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_phone_number",
			Message: "Phone number must be in international format (e.g., +1234567890)",
		})
		return
	}

	// Get auth service
	authService := GetAuthService()
	if authService == nil {
		log.Println("Auth service not initialized")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "service_unavailable",
			Message: "Authentication service is not available",
		})
		return
	}

	// Send OTP
	if err := authService.SendOTP(c.Request.Context(), req.PhoneNumber); err != nil {
		log.Printf("Failed to send OTP: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "otp_send_failed",
			Message: "Failed to send OTP. Please try again.",
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Message: "OTP sent successfully to your WhatsApp",
	})
}

// VerifyOTPHandler handles the verify OTP request
func VerifyOTPHandler(c *gin.Context) {
	var req VerifyOTPRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Get auth service
	authService := GetAuthService()
	if authService == nil {
		log.Println("Auth service not initialized")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "service_unavailable",
			Message: "Authentication service is not available",
		})
		return
	}

	// Verify OTP
	authResponse, err := authService.VerifyOTP(c.Request.Context(), req.PhoneNumber, req.OTP)
	if err != nil {
		log.Printf("OTP verification failed: %v", err)

		// Handle specific errors
		switch err {
		case ErrInvalidOTP:
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_otp",
				Message: "The OTP you entered is incorrect",
			})
		case ErrExpiredOTP:
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "expired_otp",
				Message: "The OTP has expired. Please request a new one.",
			})
		case ErrOTPNotFound:
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "otp_not_found",
				Message: "No OTP found for this phone number. Please request a new one.",
			})
		case ErrTooManyAttempts:
			c.JSON(http.StatusTooManyRequests, ErrorResponse{
				Error:   "too_many_attempts",
				Message: "Too many failed attempts. Please request a new OTP.",
			})
		default:
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "verification_failed",
				Message: "Failed to verify OTP. Please try again.",
			})
		}
		return
	}

	// Return successful response with tokens
	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"message":       "Authentication successful",
		"token":         authResponse.Token,
		"refresh_token": authResponse.RefreshToken,
		"user":          authResponse.User,
	})
}

// RefreshTokenHandler handles token refresh requests
func RefreshTokenHandler(c *gin.Context) {
	var req RefreshTokenRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Get auth service
	authService := GetAuthService()
	if authService == nil {
		log.Println("Auth service not initialized")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "service_unavailable",
			Message: "Authentication service is not available",
		})
		return
	}

	// Refresh token
	authResponse, err := authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		log.Printf("Token refresh failed: %v", err)
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "refresh_failed",
			Message: "Failed to refresh token. Please login again.",
		})
		return
	}

	// Return new tokens
	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"message":       "Token refreshed successfully",
		"token":         authResponse.Token,
		"refresh_token": authResponse.RefreshToken,
		"user":          authResponse.User,
	})
}

// LogoutHandler handles logout requests (client-side token removal)
func LogoutHandler(c *gin.Context) {
	// In a stateless JWT system, logout is primarily handled client-side
	// by removing the token. Here we just acknowledge the logout.
	// In production, you might want to:
	// 1. Blacklist the token in Redis
	// 2. Track active sessions
	// 3. Revoke refresh tokens

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Logged out successfully",
	})
}

// GetProfileHandler returns the current user's profile
func GetProfileHandler(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	// Get user role from context
	role, _ := c.Get("role")
	phone, _ := c.Get("phone")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"user": gin.H{
			"user_id": userID,
			"phone":   phone,
			"role":    role,
		},
	})
}
