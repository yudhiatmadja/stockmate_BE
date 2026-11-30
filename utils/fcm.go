package utils

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/models"
)

// SendExpoPush sends push via Expo Push API. Tokens are ExponentPushToken[...].
// If no tokens, it does nothing. Failures are logged, never fatal.
func SendExpoPush(tokens []string, title, body string, data map[string]interface{}) {
	if len(tokens) == 0 {
		return
	}
	type msg struct {
		To    string                 `json:"to"`
		Title string                 `json:"title"`
		Body  string                 `json:"body"`
		Data  map[string]interface{} `json:"data,omitempty"`
	}
	var messages []msg
	for _, tk := range tokens {
		if tk == "" {
			continue
		}
		messages = append(messages, msg{To: tk, Title: title, Body: body, Data: data})
	}
	if len(messages) == 0 {
		return
	}
	raw, _ := json.Marshal(messages)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post("https://exp.host/--/api/v2/push/send", "application/json", bytes.NewReader(raw))
	if err != nil {
		log.Printf("expo push failed: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		log.Printf("expo push status %d", resp.StatusCode)
	}
}

// TenantPushTokens returns all device tokens for a tenant.
func TenantPushTokens(tenantID string) []string {
	var devices []models.Device
	if err := config.DB.Where("tenant_id = ?", tenantID).Find(&devices).Error; err != nil {
		return nil
	}
	out := make([]string, 0, len(devices))
	for _, d := range devices {
		out = append(out, d.Token)
	}
	return out
}

// NotifyLowStock sends low stock alert to tenant devices.
func NotifyLowStock(tenantID, productName string, stok int) {
	tokens := TenantPushTokens(tenantID)
	if len(tokens) == 0 {
		return
	}
	title := "Stok menipis"
	body := productName + " tersisa " + Itoa(stok)
	SendExpoPush(tokens, title, body, map[string]interface{}{"type": "low_stock"})
}

// Itoa converts int to string without importing strconv in hot path.
func Itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := make([]byte, 0, 8)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	if neg {
		buf = append([]byte{'-'}, buf...)
	}
	return string(buf)
}
