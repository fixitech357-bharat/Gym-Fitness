package httpapi

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// uploadToCloudinary uploads image bytes to Cloudinary with a signed request
// and returns the public HTTPS URL. Requires CLOUDINARY_CLOUD_NAME,
// CLOUDINARY_API_KEY and CLOUDINARY_API_SECRET.
func (s *Server) uploadToCloudinary(ctx context.Context, data []byte, subfolder string) (string, error) {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	folder := strings.Trim(s.cfg.CloudinaryFolder, "/")
	if subfolder != "" {
		if folder != "" {
			folder += "/" + subfolder
		} else {
			folder = subfolder
		}
	}
	signParams := "folder=" + folder + "&timestamp=" + ts
	sum := sha1.Sum([]byte(signParams + s.cfg.CloudinaryAPISecret))
	signature := hex.EncodeToString(sum[:])

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("api_key", s.cfg.CloudinaryAPIKey)
	_ = mw.WriteField("timestamp", ts)
	_ = mw.WriteField("folder", folder)
	_ = mw.WriteField("signature", signature)
	fw, err := mw.CreateFormFile("file", "logo")
	if err != nil {
		return "", err
	}
	if _, err := fw.Write(data); err != nil {
		return "", err
	}
	if err := mw.Close(); err != nil {
		return "", err
	}

	endpoint := fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", url.PathEscape(s.cfg.CloudinaryCloudName))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("cloudinary status %d: %s", resp.StatusCode, string(respBody))
	}
	var out struct {
		SecureURL string `json:"secure_url"`
	}
	if err := json.Unmarshal(respBody, &out); err != nil || out.SecureURL == "" {
		return "", fmt.Errorf("invalid cloudinary response: %s", string(respBody))
	}
	return out.SecureURL, nil
}
