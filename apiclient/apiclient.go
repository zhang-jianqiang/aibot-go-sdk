package apiclient

import (
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhang-jianqiang/aibot-go-sdk/types"
)

type WeComApiClient struct {
	httpClient *http.Client
	logger     types.Logger
}

func NewWeComApiClient(logger types.Logger, timeout int) *WeComApiClient {
	return &WeComApiClient{
		httpClient: &http.Client{
			Timeout: time.Duration(timeout) * time.Millisecond,
		},
		logger: logger,
	}
}

func (c *WeComApiClient) DownloadFileRaw(fileURL string) ([]byte, string, error) {
	c.logger.Info("Downloading file...")

	resp, err := c.httpClient.Get(fileURL)
	if err != nil {
		c.logger.Error("File download failed: " + err.Error())
		return nil, "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Error("File download failed: " + err.Error())
		return nil, "", err
	}

	filename := extractFilename(resp.Header.Get("Content-Disposition"))

	c.logger.Info("File downloaded successfully")
	return data, filename, nil
}

func extractFilename(contentDisposition string) string {
	if contentDisposition == "" {
		return ""
	}

	// Try RFC 5987 encoding first: filename*=UTF-8''xxx
	if idx := strings.Index(contentDisposition, "filename*=UTF-8''"); idx >= 0 {
		filename := contentDisposition[idx+len("filename*=UTF-8''"):]
		if semicolon := strings.IndexAny(filename, ";"); semicolon >= 0 {
			filename = filename[:semicolon]
		}
		filename, _ = url.QueryUnescape(strings.TrimSpace(filename))
		return filename
	}

	// Try filename="xxx" or filename=xxx
	if idx := strings.Index(contentDisposition, "filename="); idx >= 0 {
		filename := contentDisposition[idx+len("filename="):]
		filename = strings.Trim(filename, `" `)
		filename, _ = url.QueryUnescape(filename)
		return filepath.Base(filename)
	}

	return ""
}
