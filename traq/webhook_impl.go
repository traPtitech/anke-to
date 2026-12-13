package traq

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	netUrl "net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

// Webhook Webhookの構造体
type Webhook struct{}

// NewWebhook Webhookのコンストラクター
func NewWebhook() *Webhook {
	return new(Webhook)
}

// MessageLimit traQのメッセージの最大文字数
// ref: https://github.com/traPtitech/traQ/blob/d6d3981/router/v3/messages.go
const MessageLimit = 10000

const maxWebhookResponseBodyBytes = 1 << 20

var skipWebhookLogOnce sync.Once

// PostMessage Webhookでのメッセージの投稿
func (*Webhook) PostMessage(message string) error {
	webhookID := strings.TrimSpace(os.Getenv("TRAQ_WEBHOOK_ID"))
	if webhookID == "" {
		skipWebhookLogOnce.Do(func() {
			log.Println("TRAQ_WEBHOOK_ID is not set; skipping traQ webhook notification")
		})
		return nil
	}
	baseURL := strings.TrimSpace(os.Getenv("TRAQ_WEBHOOK_BASE_URL"))
	if baseURL == "" {
		baseURL = "https://q.trap.jp/api/v3/webhooks"
	}
	url := strings.TrimRight(baseURL, "/") + "/" + webhookID
	req, err := http.NewRequest("POST",
		url,
		strings.NewReader(message))
	if err != nil {
		return err
	}

	req.Header.Set(echo.HeaderContentType, echo.MIMETextPlainCharsetUTF8)
	messageHMAC, err := calcHMACSHA1(message)
	if err != nil {
		return err
	}
	req.Header.Set("X-TRAQ-Signature", messageHMAC)

	query := netUrl.Values{}
	query.Add("embed", "1")
	req.URL.RawQuery = query.Encode()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	sb := &strings.Builder{}
	_, err = io.Copy(sb, io.LimitReader(resp.Body, maxWebhookResponseBodyBytes))
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("webhook request failed with status %d: %s", resp.StatusCode, sb.String())
	}

	fmt.Printf("Message sent to %s, message: %s, response: %s\n", url, message, sb.String())

	return nil
}

func calcHMACSHA1(message string) (string, error) {
	mac := hmac.New(sha1.New, []byte(os.Getenv("TRAQ_WEBHOOK_SECRET")))
	_, err := mac.Write([]byte(message))
	if err != nil {
		return "", fmt.Errorf("failed to write message to mac: %w", err)
	}
	return hex.EncodeToString(mac.Sum(nil)), nil
}
