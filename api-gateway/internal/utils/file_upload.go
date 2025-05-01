package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Acad600-TPA/WEB-PL-242/api-gateway/config"
)

func UploadImageToSupabase(fileHeader *multipart.FileHeader, objectName string) (string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		log.Printf("fileHeader.Open() error: %v", err)
		return "", err
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Failed to read file: %v", err)
		return "", err
	}

	conf := config.GetInstance()
	supabaseUrl := conf.SupabaseUrl
	supabaseKey := conf.SupabaseKey
	supabaseBucket := conf.SupabaseBucket

	uploadURL := fmt.Sprintf("%s/storage/v1/object/%s/%s",
		supabaseUrl,
		supabaseBucket,
		objectName)

	req, err := http.NewRequest("POST", uploadURL, bytes.NewReader(fileBytes))
	if err != nil {
		log.Printf("Failed to create request: %v", err)
		return "", err
	}

	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" {
		contentType = http.DetectContentType(fileBytes)
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+supabaseKey)
	req.Header.Set("x-upsert", "true")

	log.Printf("Uploading to Supabase: url=%s, bucket=%s, object=%s, content-type=%s",
		supabaseUrl, supabaseBucket, objectName, contentType)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to upload file: %v", err)
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response: %v", err)
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("Upload failed: Status=%d, Response=%s", resp.StatusCode, string(body))
		return "", fmt.Errorf("upload failed: %s", resp.Status)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		log.Printf("Failed to parse response: %v", err)
	}

	publicUrl := fmt.Sprintf("%s/storage/v1/object/public/%s/%s",
		supabaseUrl, supabaseBucket, objectName)

	log.Printf("Upload successful: %s", publicUrl)
	return publicUrl, nil
}

func InferMediaType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".avif", ".bmp", ".tiff":
		return "Image"
	case ".gif":
		return "GIF"
	case ".mp4", ".webm", ".mov", ".avi", ".mkv", ".flv", ".wmv":
		return "Video"
	default:
		return ""
	}
}
