package auth

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/smtp"
	"os"
	"time"

	"note-app/internal/database"
	"note-app/pkg/models"
	"note-app/pkg/utils"
)

var jwtManager *utils.JWTManager
var hashManager *utils.HashManager

func Init(jwtSecret, refreshSecret string, expiresIn, refreshIn time.Duration, saltRounds int) {
	jwtManager = utils.NewJWTManager(jwtSecret, refreshSecret, expiresIn, refreshIn)
	hashManager = utils.NewHashManager(saltRounds)
}

func GetJWTManager() *utils.JWTManager {
	return jwtManager
}

func Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if req.Email == "" || req.Password == "" {
		utils.SendError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	// Check if user already exists
	ctx, cancel := utils.GetContext(10)
	defer cancel()

	var existingUser models.User
	err := database.UsersCollection.FindOne(ctx, map[string]string{"email": req.Email}).Decode(&existingUser)
	if err == nil {
		utils.SendError(w, http.StatusConflict, "User already exists")
		return
	}

	// Hash password
	hashedPassword, err := hashManager.HashPassword(req.Password)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Generate OTP
	otp, err := generateOTP()
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to generate OTP")
		return
	}

	// Create user with OTP
	user := models.User{
		Email:      req.Email,
		Password:   hashedPassword,
		IsVerified: false,
		OTP:        otp,
		OTPExpires: time.Now().Add(15 * time.Minute),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	result, err := database.UsersCollection.InsertOne(ctx, user)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	user.ID = result.InsertedID.(utils.ObjectID)
	user.Password = "" // Remove password from response

	// Send OTP email (don't fail registration if email sending fails)
	if err := sendOTPEmail(user.Email, otp); err != nil {
		log.Println("Failed to send OTP email:", err)
	}

	utils.SendSuccess(w, http.StatusCreated, map[string]interface{}{
		"user":    user,
		"message": "User registered. Please check your email for OTP verification.",
	}, "User registered successfully")
}

func Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if req.Email == "" || req.Password == "" {
		utils.SendError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	// Find user
	ctx, cancel := utils.GetContext(10)
	defer cancel()

	var user models.User
	err := database.UsersCollection.FindOne(ctx, map[string]string{"email": req.Email}).Decode(&user)
	if err != nil {
		utils.SendError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Verify password
	err = hashManager.CheckPassword(user.Password, req.Password)
	if err != nil {
		utils.SendError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Ensure user is verified
	if !user.IsVerified {
		utils.SendError(w, http.StatusForbidden, "Please verify your email before logging in")
		return
	}

	// Generate tokens
	accessToken, err := jwtManager.GenerateAccessToken(user.ID.Hex(), user.Email)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to generate access token")
		return
	}

	refreshToken, err := jwtManager.GenerateRefreshToken(user.ID.Hex(), user.Email)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to generate refresh token")
		return
	}

	user.Password = "" // Remove password from response

	response := models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
		ExpiresIn:    int64(jwtManager.ExpiresIn.Seconds()),
	}

	utils.SendSuccess(w, http.StatusOK, response, "Login successful")
}

func Verify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if req.Email == "" || req.OTP == "" {
		utils.SendError(w, http.StatusBadRequest, "Email and OTP are required")
		return
	}

	ctx, cancel := utils.GetContext(10)
	defer cancel()

	var user models.User
	err := database.UsersCollection.FindOne(ctx, map[string]string{"email": req.Email}).Decode(&user)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "User not found")
		return
	}

	if user.IsVerified {
		utils.SendSuccess(w, http.StatusOK, nil, "User already verified")
		return
	}

	// Check OTP validity
	if user.OTP == "" || user.OTP != req.OTP || time.Now().After(user.OTPExpires) {
		utils.SendError(w, http.StatusBadRequest, "Invalid or expired OTP")
		return
	}

	// Mark user as verified and remove OTP
	update := map[string]interface{}{
		"$set": map[string]interface{}{
			"isVerified": true,
			"updatedAt":  time.Now(),
		},
		"$unset": map[string]interface{}{
			"otp":        "",
			"otpExpires": "",
		},
	}

	_, err = database.UsersCollection.UpdateOne(ctx, map[string]interface{}{"_id": user.ID}, update)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to verify user")
		return
	}

	// Generate JWT tokens for verified user
	accessToken, err := jwtManager.GenerateAccessToken(user.ID.Hex(), user.Email)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to generate access token")
		return
	}

	refreshToken, err := jwtManager.GenerateRefreshToken(user.ID.Hex(), user.Email)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to generate refresh token")
		return
	}

	user.Password = "" // Remove password from response
	user.IsVerified = true

	response := models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
		ExpiresIn:    int64(jwtManager.ExpiresIn.Seconds()),
	}

	utils.SendSuccess(w, http.StatusOK, response, "Email verified successfully")
}

func RefreshToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// TODO: Implement refresh token logic
	utils.SendSuccess(w, http.StatusOK, nil, "Token refreshed successfully")
}

// generateOTP generates a 6-digit OTP
func generateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// sendOTPEmail sends OTP to user's email
func sendOTPEmail(to, otp string) error {
	from := os.Getenv("NODEMAILER_EMAIL")
	pass := os.Getenv("NODEMAILER_PASSWORD")

	if from == "" || pass == "" {
		return fmt.Errorf("email credentials not configured")
	}

	subject := "Your Note App Verification Code"
	body := fmt.Sprintf("Your verification code is: %s\n\nThis code will expire in 15 minutes.", otp)

	msg := "From: " + from + "\n" +
		"To: " + to + "\n" +
		"Subject: " + subject + "\n\n" +
		body

	auth := smtp.PlainAuth("", from, pass, "smtp.gmail.com")
	return smtp.SendMail("smtp.gmail.com:587", auth, from, []string{to}, []byte(msg))
}
