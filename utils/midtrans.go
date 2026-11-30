package utils

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"stockmate-backend/config"
)

// SnapResult holds token + redirect URL from Midtrans Snap API.
type SnapResult struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// CreateSnapTransaction calls Midtrans Snap API via REST and returns token + redirect_url.
// orderID must be unique, grossAmount in IDR.
func CreateSnapTransaction(orderID string, grossAmount int64) (SnapResult, error) {
	if config.App.MidtransServerKey == "" {
		return SnapResult{}, errors.New("MIDTRANS_SERVER_KEY is not configured")
	}
	payload := map[string]interface{}{
		"transaction_details": map[string]interface{}{
			"order_id":     orderID,
			"gross_amount": grossAmount,
		},
		"credit_card": map[string]interface{}{"secure": true},
		"expiry": map[string]interface{}{
			"start_time": fmt.Sprintf("%s +0700", time.Now().Format("2006-01-02 15:04:05")),
			"unit":       "day",
			"duration":   1,
		},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", config.App.MidtransBaseURL()+"/transactions", bytes.NewReader(body))
	if err != nil {
		return SnapResult{}, err
	}
	auth := base64.StdEncoding.EncodeToString([]byte(config.App.MidtransServerKey + ":"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Basic "+auth)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return SnapResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return SnapResult{}, fmt.Errorf("midtrans snap error %d: %s", resp.StatusCode, string(raw))
	}
	var out SnapResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return SnapResult{}, err
	}
	if out.Token == "" {
		return SnapResult{}, errors.New("midtrans did not return snap token")
	}
	return out, nil
}
