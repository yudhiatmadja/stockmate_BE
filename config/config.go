package config

import (
	"os"
	"strconv"
)

// Config holds application configuration from environment.
type Config struct {
	Port               string
	DatabaseURL        string
	JWTSecret          string
	MidtransServerKey  string
	MidtransClientKey  string
	MidtransProduction bool
	SubscriptionPrice  int64
	SubscriptionYearlyPrice int64
	TrialDays          int
	FreeMaxProducts    int
	FreeMaxTrxMonthly  int
	FreeMaxBranches    int
	GraceDays          int
	PointsEarnPer      int64
	PointsRpValue      int64
	SMTPHost           string
	SMTPPort           string
	SMTPUser           string
	SMTPPass           string
	SMTPFrom           string
	DigestEnabled      bool
}

var App Config

// Load reads environment variables into App with sane defaults.
func Load() {
	App = Config{
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        getEnv("DATABASE_URL", ""),
		JWTSecret:          getEnv("JWT_SECRET", "changeme-supersecret"),
		MidtransServerKey:  getEnv("MIDTRANS_SERVER_KEY", ""),
		MidtransClientKey:  getEnv("MIDTRANS_CLIENT_KEY", ""),
		MidtransProduction: getEnv("MIDTRANS_IS_PRODUCTION", "false") == "true",
		SubscriptionPrice:       int64(getEnvInt("SUBSCRIPTION_PRICE", 25000)),
		SubscriptionYearlyPrice: int64(getEnvInt("SUBSCRIPTION_YEARLY_PRICE", 250000)),
		TrialDays:          getEnvInt("TRIAL_DAYS", 14),
		FreeMaxProducts:    getEnvInt("FREE_MAX_PRODUCTS", 30),
		FreeMaxTrxMonthly:  getEnvInt("FREE_MAX_TRX_MONTHLY", 100),
		FreeMaxBranches:    getEnvInt("FREE_MAX_BRANCHES", 1),
		GraceDays:          getEnvInt("GRACE_DAYS", 3),
		PointsEarnPer:      int64(getEnvInt("POINTS_EARN_PER", 10000)),
		PointsRpValue:      int64(getEnvInt("POINTS_RP_VALUE", 100)),
		SMTPHost:           getEnv("SMTP_HOST", ""),
		SMTPPort:           getEnv("SMTP_PORT", "587"),
		SMTPUser:           getEnv("SMTP_USER", ""),
		SMTPPass:           getEnv("SMTP_PASS", ""),
		SMTPFrom:           getEnv("SMTP_FROM", ""),
		DigestEnabled:      getEnv("DIGEST_ENABLED", "false") == "true",
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

// MidtransBaseURL returns Snap API base URL depending on environment.
func (c Config) MidtransBaseURL() string {
	if c.MidtransProduction {
		return "https://app.midtrans.com/snap/v1"
	}
	return "https://app.sandbox.midtrans.com/snap/v1"
}

// MidtransStatusURL returns Core API base URL for transaction status.
func (c Config) MidtransStatusURL() string {
	if c.MidtransProduction {
		return "https://api.midtrans.com/v2"
	}
	return "https://api.sandbox.midtrans.com/v2"
}
