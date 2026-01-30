package user

import (
	"net/http"
	"time"

	"note-app/internal/database"
	"note-app/internal/middleware"
	"note-app/pkg/models"
	"note-app/pkg/utils"
)

func GetProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ctx, cancel := utils.GetContext(10)
	defer cancel()

	var user models.User
	err := database.UsersCollection.FindOne(ctx, map[string]interface{}{"_id": userID}).Decode(&user)
	if err != nil {
		utils.SendError(w, http.StatusNotFound, "User not found")
		return
	}

	// Remove sensitive data from response
	user.Password = ""
	user.OTP = ""
	user.OTPExpires = utils.GetCurrentTime().Add(-24 * time.Hour) // Clear OTP expiration

	utils.SendSuccess(w, http.StatusOK, map[string]interface{}{
		"_id":        user.ID.Hex(),
		"email":      user.Email,
		"isVerified": user.IsVerified,
		"avatarUrl":  user.AvatarURL,
		"createdAt":  user.CreatedAt,
		"updatedAt":  user.UpdatedAt,
	}, "Profile retrieved successfully")
}

func UploadAvatar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := middleware.GetUserIDFromContext(r)
	if !ok {
		utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse multipart form (max 10MB)
	err := r.ParseMultipartForm(10 << 20) // 10MB
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Failed to parse form data")
		return
	}

	// Get file from form
	file, header, err := r.FormFile("avatar")
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Avatar file is required")
		return
	}
	defer file.Close()

	// Validate file type
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}

	if !allowedTypes[header.Header.Get("Content-Type")] {
		utils.SendError(w, http.StatusBadRequest, "Invalid file type. Only JPG, PNG, GIF, and WebP are allowed")
		return
	}

	// Upload to Cloudinary (using upload preset approach)
	cloudinarySimpleAPIService := utils.GetCloudinarySimpleAPIService()
	var avatarURL string
	var uploadErr error

	if cloudinarySimpleAPIService != nil {
		avatarURL, uploadErr = cloudinarySimpleAPIService.UploadImage(file, header, userID.Hex())
		if uploadErr != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to upload avatar: "+uploadErr.Error())
			return
		}
	} else {
		// Fallback to simple implementation
		avatarURL, uploadErr = utils.UploadAvatar(userID.Hex())
		if uploadErr != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to upload avatar: "+uploadErr.Error())
			return
		}
	}

	// Update user's avatar URL in database
	ctx, cancel := utils.GetContext(10)
	defer cancel()

	update := map[string]interface{}{
		"$set": map[string]interface{}{
			"avatarUrl": avatarURL,
			"updatedAt": utils.GetCurrentTime(),
		},
	}

	_, err = database.UsersCollection.UpdateOne(ctx, map[string]interface{}{"_id": userID}, update)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to update user avatar")
		return
	}

	utils.SendSuccess(w, http.StatusOK, map[string]interface{}{
		"avatarUrl": avatarURL,
		"message":   "Avatar uploaded successfully",
	}, "Avatar uploaded successfully")
}
