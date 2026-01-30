package utils

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

type CloudinaryHTTPService struct {
	cloudName string
	apiKey    string
	apiSecret string
}

var cloudinaryHTTPService *CloudinaryHTTPService

func InitCloudinaryHTTP() error {
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return fmt.Errorf("cloudinary credentials not configured")
	}

	cloudinaryHTTPService = &CloudinaryHTTPService{
		cloudName: cloudName,
		apiKey:    apiKey,
		apiSecret: apiSecret,
	}
	return nil
}

func GetCloudinaryHTTPService() *CloudinaryHTTPService {
	return cloudinaryHTTPService
}

// CloudinaryUploadResponse represents the response from Cloudinary upload API
type CloudinaryUploadResponse struct {
	PublicID     string `json:"public_id"`
	SecureURL    string `json:"secure_url"`
	URL          string `json:"url"`
	ResourceType string `json:"resource_type"`
	CreatedAt    string `json:"created_at"`
}

// UploadImage uploads an image to Cloudinary using HTTP API with proper signing
func (cs *CloudinaryHTTPService) UploadImage(file multipart.File, header *multipart.FileHeader, userID string) (string, error) {
	if cs == nil {
		return "", fmt.Errorf("cloudinary service not initialized")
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

	// Create base64 string
	base64String := base64.StdEncoding.EncodeToString(fileBytes)

	// Create data URI
	dataURI := fmt.Sprintf("data:%s;base64,%s", contentType, base64String)

	// Prepare parameters for signed upload
	timestamp := time.Now().Unix()
	params := map[string]string{
		"public_id":     fmt.Sprintf("user_%s_avatar", userID),
		"folder":        "note-app/avatars",
		"timestamp":     fmt.Sprintf("%d", timestamp),
		"resource_type": "image",
	}

	// Generate signature
	signature := cs.generateSignature(params)

	// Build form data for multipart upload
	formData := url.Values{}
	formData.Set("file", dataURI)
	formData.Set("public_id", params["public_id"])
	formData.Set("folder", params["folder"])
	formData.Set("timestamp", params["timestamp"])
	formData.Set("resource_type", params["resource_type"])
	formData.Set("signature", signature)
	formData.Set("api_key", cs.apiKey)

	// Build the URL
	uploadURL := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", cs.cloudName)

	// Create HTTP request
	req, err := http.NewRequest("POST", uploadURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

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
	var uploadResp CloudinaryUploadResponse
	if err := json.Unmarshal(respBody, &uploadResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return uploadResp.SecureURL, nil
}

// generateSignature creates a proper SHA1 signature for Cloudinary API requests
func (cs *CloudinaryHTTPService) generateSignature(params map[string]string) string {
	// Remove api_key and file from signature calculation
	paramsCopy := make(map[string]string)
	for k, v := range params {
		if k != "api_key" && k != "file" {
			paramsCopy[k] = v
		}
	}

	// Sort parameters alphabetically
	var keys []string
	for k := range paramsCopy {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Create signature string - Cloudinary expects format: param1=value1&param2=value2...secret
	var signatureParts []string
	for _, k := range keys {
		signatureParts = append(signatureParts, fmt.Sprintf("%s=%s", k, paramsCopy[k]))
	}
	signatureString := strings.Join(signatureParts, "&") + cs.apiSecret

	// Generate SHA1 hash and convert to hex
	hash := sha1.Sum([]byte(signatureString))
	return fmt.Sprintf("%x", hash)
}
