package utils

import (
	"fmt"
	"os"
)

// Simple Cloudinary service for now - returns placeholder URL
// In production, you would integrate with actual Cloudinary API

func UploadAvatar(userID string) (string, error) {
	// For now, return a placeholder URL
	// In production, integrate with actual Cloudinary
	avatarURL := fmt.Sprintf("https://res.cloudinary.com/demo/image/upload/avatars/user_%s_avatar.jpg", userID)
	
	// Check if Cloudinary is configured
	if os.Getenv("CLOUDINARY_CLOUD_NAME") == "" {
		return "", fmt.Errorf("cloudinary not configured")
	}
	
	return avatarURL, nil
}
