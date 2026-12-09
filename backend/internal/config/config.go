package config

import (
	"errors"
	"strconv"
	"net/http"
	"os"
	"strings"
	"time"
)

type Config struct {
	Port           string
	DatabaseURL    string
	FrontendOrigin string
	CookieSecure   bool
	SameSite       http.SameSite
	SessionTTL     time.Duration
	RateAuth       int // login/register attempts per minute per IP
	RateWrite      int // mutating requests per minute per IP
	RateGeneral    int // all requests per minute per IP

	// PaymentWindow is how long an approved reservation waits for payment before it is cancelled.
	PaymentWindow time.Duration

	// QRISStatic is the shop's static QRIS string; empty = sandbox QR codes.
	QRISStatic string
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil && n > 0 {
		return n
	}
	return def
}

func Load() (Config, error) {
	c := Config{
		Port:           env("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		FrontendOrigin: env("FRONTEND_ORIGIN", "http://localhost:3000"),
		CookieSecure:   env("COOKIE_SECURE", "false") == "true",
		SessionTTL:     7 * 24 * time.Hour,
		SameSite:       http.SameSiteLaxMode,
		RateAuth:       envInt("RATE_LIMIT_AUTH_PER_MIN", 10),
		RateWrite:      envInt("RATE_LIMIT_WRITE_PER_MIN", 60),
		RateGeneral:    envInt("RATE_LIMIT_GENERAL_PER_MIN", 300),
		PaymentWindow:  time.Duration(envInt("RESERVATION_PAYMENT_HOURS", 24)) * time.Hour,
		QRISStatic:     strings.TrimSpace(os.Getenv("QRIS_STATIC_PAYLOAD")),
	}
	switch strings.ToLower(env("COOKIE_SAMESITE", "lax")) {
	case "strict":
		c.SameSite = http.SameSiteStrictMode
	case "none":
		c.SameSite = http.SameSiteNoneMode
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	return c, nil
}
