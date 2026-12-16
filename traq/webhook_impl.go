package traq

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"errors"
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
		return errors.New("failed to create webhook request")
	}

	req.Header.Set(echo.HeaderContentType, echo.MIMETextPlainCharsetUTF8)
	req.Header.Set("X-TRAQ-Signature", calcHMACSHA1(message))

	query := netUrl.Values{}
	query.Add("embed", "1")
	req.URL.RawQuery = query.Encode()

	// URL に通知先の識別子を含むため、URL を記録する HTTP トレースの対象から外す。
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("failed to send webhook request")
	}
	defer resp.Body.Close()

	_, err = io.Copy(io.Discard, io.LimitReader(resp.Body, maxWebhookResponseBodyBytes))
	if err != nil {
		return errors.New("failed to read response body")
	}

	if resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("webhook request failed with status %d", resp.StatusCode)
	}

	return nil
}

func calcHMACSHA1(message string) string {
	mac := hmac.New(sha1.New, []byte(os.Getenv("TRAQ_WEBHOOK_SECRET")))
	// hash.Hash の Write はエラーを返さない
	mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}
