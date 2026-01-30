package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

// Simple Cloudinary upload using upload preset (easier to implement)
type CloudinarySimpleAPIService struct {
	cloudName  string
	apiKey     string
	apiSecret  string
	presetName string
}

var cloudinarySimpleAPIService *CloudinarySimpleAPIService

func InitCloudinarySimpleAPI() error {
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")
	presetName := os.Getenv("CLOUDINARY_UPLOAD_PRESET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return fmt.Errorf("cloudinary credentials not configured")
	}

	// If no preset specified, use a default one
	if presetName == "" {
		presetName = "note_app_avatars"
	}

	cloudinarySimpleAPIService = &CloudinarySimpleAPIService{
		cloudName:  cloudName,
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		presetName: presetName,
	}
	return nil
}

func GetCloudinarySimpleAPIService() *CloudinarySimpleAPIService {
	return cloudinarySimpleAPIService
}

// CloudinaryUploadResponse represents the response from Cloudinary upload API
type CloudinarySimpleUploadResponse struct {
	PublicID     string `json:"public_id"`
	SecureURL    string `json:"secure_url"`
	URL          string `json:"url"`
	ResourceType string `json:"resource_type"`
	CreatedAt    string `json:"created_at"`
}

// UploadImage uploads an image to Cloudinary using upload preset (unsigned upload)
func (cs *CloudinarySimpleAPIService) UploadImage(file multipart.File, header *multipart.FileHeader, userID string) (string, error) {
	if cs == nil {
		return "", fmt.Errorf("cloudinary service not initialized")
	}

	// First, try to create the upload preset if it doesn't exist
	if err := cs.CreateUploadPreset(); err != nil {
		// If preset creation fails, try the upload anyway (it might already exist)
		fmt.Printf("Warning: Could not create upload preset: %v\n", err)
	}

	// Read file content
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Get file type from header
	contentType := header.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		return "", fmt.Errorf("invalid file type: %s", contentType)
	}

	// Create multipart form data
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add file
	part, err := writer.CreateFormFile("file", "avatar.jpg")
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}
	_, err = part.Write(fileBytes)
	if err != nil {
		return "", fmt.Errorf("failed to write file data: %w", err)
	}

	// Add other form fields
	writer.WriteField("upload_preset", cs.presetName)
	writer.WriteField("public_id", fmt.Sprintf("user_%s_avatar", userID))
	writer.WriteField("folder", "note-app/avatars")
	writer.WriteField("resource_type", "image")

	err = writer.Close()
	if err != nil {
		return "", fmt.Errorf("failed to close writer: %w", err)
	}

	// Build the URL
	uploadURL := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", cs.cloudName)

	// Create HTTP request
	req, err := http.NewRequest("POST", uploadURL, body)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse response
	var uploadResp CloudinarySimpleUploadResponse
	if err := json.Unmarshal(respBody, &uploadResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return uploadResp.SecureURL, nil
}

// CreateUploadPreset creates an upload preset in Cloudinary (one-time setup)
func (cs *CloudinarySimpleAPIService) CreateUploadPreset() error {
	if cs == nil {
		return fmt.Errorf("cloudinary service not initialized")
	}

	// Prepare preset data
	presetData := map[string]interface{}{
		"name":            cs.presetName,
		"unsigned":        true,
		"folder":          "note-app/avatars",
		"tags":            []string{"avatar"},
		"allowed_formats": []string{"jpg", "jpeg", "png", "gif", "webp"},
		"max_file_size":   10485760, // 10MB
	}

	jsonData, err := json.Marshal(presetData)
	if err != nil {
		return fmt.Errorf("failed to marshal preset data: %w", err)
	}

	// Create request
	presetURL := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/upload_presets", cs.cloudName)
	req, err := http.NewRequest("POST", presetURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create preset request: %w", err)
	}

	// Set authentication headers
	req.SetBasicAuth(cs.apiKey, cs.apiSecret)
	req.Header.Set("Content-Type", "application/json")

	// Send request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to create preset: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read preset response: %w", err)
	}

	// Check if preset already exists (409 means conflict, which is fine)
	if resp.StatusCode == http.StatusConflict {
		fmt.Printf("Upload preset '%s' already exists\n", cs.presetName)
		return nil
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to create preset with status %d: %s", resp.StatusCode, string(respBody))
	}

	fmt.Printf("Successfully created upload preset '%s'\n", cs.presetName)
	return nil
}
