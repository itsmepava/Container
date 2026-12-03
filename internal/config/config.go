// Package config reads settings from the environment.
package config

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr         string
	BaseURL      string
	DatabaseURL  string
	DataDir      string
	FileKey      []byte // 32 bytes, AES-256
	DevMode      bool
	CookieSecure bool

	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	SMTPFrom string

	// SMSWebhookURL receives POST {"to":..., "message":...} for OTP texts.
	SMSWebhookURL   string
	SMSWebhookToken string
	// How the webhook expects the token: SMS_WEBHOOK_AUTH_HEADER (default
	// Authorization) and SMS_WEBHOOK_AUTH_SCHEME (default Bearer when the
	// header is Authorization, none otherwise; "none" for a bare token).
	SMSWebhookAuthHeader string
	SMSWebhookAuthScheme string
	// SMS_WEBHOOK_HEADERS: extra headers, "Name: value; Name2: value2".
	SMSWebhookHeaders map[string]string
	// Body: SMS_WEBHOOK_TO_FIELD / SMS_WEBHOOK_MESSAGE_FIELD (default to /
	// message), SMS_WEBHOOK_FIELDS fixed extras "key=value; key2=value2"
	// (e.g. user_id, api_key, sender_id), SMS_WEBHOOK_STRIP_PLUS=true sends
	// 94771234567 instead of +94771234567.
	SMSToField      string
	SMSMessageField string
	SMSExtraFields  map[string]string
	SMSStripPlus    bool

	ExpoPushURL     string
	ExpoAccessToken string
	PushEnabled     bool
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(k)))
	if v == "" {
		return def
	}
	return v == "1" || v == "true" || v == "yes"
}

// Load reads the configuration. Missing secrets fall back to development values.
func Load() Config {
	c := Config{
		Addr:                 env("ADDR", ":8080"),
		BaseURL:              strings.TrimRight(env("BASE_URL", "http://localhost:8080"), "/"),
		DatabaseURL:          env("DATABASE_URL", "postgres://eimsky:eimsky@localhost:5432/eimsky?sslmode=disable"),
		DataDir:              env("DATA_DIR", "./data"),
		DevMode:              envBool("DEV_MODE", false), // demo features are opt-in: set DEV_MODE=true for local demos
		SMTPHost:             env("SMTP_HOST", ""),
		SMTPUser:             env("SMTP_USER", ""),
		SMTPPass:             env("SMTP_PASS", ""),
		SMTPFrom:             env("SMTP_FROM", "Eimsky <no-reply@eimsky.local>"),
		SMSWebhookURL:        env("SMS_WEBHOOK_URL", ""),
		SMSWebhookToken:      env("SMS_WEBHOOK_TOKEN", ""),
		SMSWebhookAuthHeader: env("SMS_WEBHOOK_AUTH_HEADER", "Authorization"),
		SMSWebhookAuthScheme: env("SMS_WEBHOOK_AUTH_SCHEME", ""),
		SMSWebhookHeaders:    parsePairs(env("SMS_WEBHOOK_HEADERS", ""), ":"),
		SMSToField:           env("SMS_WEBHOOK_TO_FIELD", "to"),
		SMSMessageField:      env("SMS_WEBHOOK_MESSAGE_FIELD", "message"),
		SMSExtraFields:       parsePairs(env("SMS_WEBHOOK_FIELDS", ""), "="),
		SMSStripPlus:         envBool("SMS_WEBHOOK_STRIP_PLUS", false),
		ExpoPushURL:          env("EXPO_PUSH_URL", "https://exp.host/--/api/v2/push/send"),
		ExpoAccessToken:      env("EXPO_ACCESS_TOKEN", ""),
		PushEnabled:          envBool("PUSH_ENABLED", true),
	}
	c.SMTPPort, _ = strconv.Atoi(env("SMTP_PORT", "587"))
	c.CookieSecure = envBool("COOKIE_SECURE", strings.HasPrefix(c.BaseURL, "https://"))
	if k := env("FILE_KEY", ""); k != "" {
		b, err := hex.DecodeString(k)
		if err != nil || len(b) != 32 {
			log.Fatal("FILE_KEY must be 64 hex characters (32 bytes)")
		}
		c.FileKey = b
	} else {
		if !c.DevMode {
			log.Fatal("FILE_KEY is required when DEV_MODE is off")
		}
		sum := sha256.Sum256([]byte("eimsky-development-file-key"))
		c.FileKey = sum[:]
	}
	return c
}

// parsePairs reads "a<sep>1; b<sep>2" (semicolons or new lines between pairs).
func parsePairs(s, sep string) map[string]string {
	out := map[string]string{}
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == '\n' }) {
		k, v, ok := strings.Cut(part, sep)
		if k = strings.TrimSpace(k); ok && k != "" {
			out[k] = strings.TrimSpace(v)
		}
	}
	return out
}
