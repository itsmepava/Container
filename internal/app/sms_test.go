package app

import (
	"context"
	"encoding/json"
	"io"
	"testing"

	"github.com/itsmepava/container/internal/config"
)

func TestBuildSMSRequest(t *testing.T) {
	ctx := context.Background()
	// Default: JSON {to, message}, Authorization: Bearer token.
	req, err := buildSMSRequest(ctx, config.Config{SMSWebhookURL: "https://sms.example/send", SMSWebhookToken: "tok", SMSWebhookAuthHeader: "Authorization"}, "+94771234567", "Your code is 123456")
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]string
	b, _ := io.ReadAll(req.Body)
	_ = json.Unmarshal(b, &body)
	if req.Header.Get("Authorization") != "Bearer tok" || body["to"] != "+94771234567" || body["message"] != "Your code is 123456" {
		t.Fatalf("default request: %v %v", req.Header, body)
	}

	// A gateway with its own key header, extra headers, renamed fields, fixed
	// fields and numbers without +.
	cfg := config.Config{SMSWebhookURL: "https://gw.example/api/v1/send", SMSWebhookToken: "k3y", SMSWebhookAuthHeader: "X-API-Key",
		SMSWebhookHeaders: map[string]string{"X-Sender": "EIMSKY"}, SMSToField: "recipient", SMSMessageField: "text",
		SMSExtraFields: map[string]string{"sender_id": "Eimsky", "user_id": "42"}, SMSStripPlus: true}
	req, _ = buildSMSRequest(ctx, cfg, "+94771234567", "hi")
	b, _ = io.ReadAll(req.Body)
	body = map[string]string{}
	_ = json.Unmarshal(b, &body)
	if req.Header.Get("X-API-Key") != "k3y" || req.Header.Get("Authorization") != "" || req.Header.Get("X-Sender") != "EIMSKY" {
		t.Fatalf("headers %v", req.Header)
	}
	if body["recipient"] != "94771234567" || body["text"] != "hi" || body["sender_id"] != "Eimsky" || body["user_id"] != "42" || body["to"] != "" {
		t.Fatalf("body %v", body)
	}

	// Explicit scheme, and "none" for a bare token in Authorization.
	req, _ = buildSMSRequest(ctx, config.Config{SMSWebhookURL: "https://x", SMSWebhookToken: "t", SMSWebhookAuthHeader: "Authorization", SMSWebhookAuthScheme: "none"}, "+1", "m")
	if req.Header.Get("Authorization") != "t" {
		t.Fatalf("bare token %q", req.Header.Get("Authorization"))
	}
	req, _ = buildSMSRequest(ctx, config.Config{SMSWebhookURL: "https://x", SMSWebhookToken: "t", SMSWebhookAuthHeader: "Authorization", SMSWebhookAuthScheme: "Token"}, "+1", "m")
	if req.Header.Get("Authorization") != "Token t" {
		t.Fatalf("scheme %q", req.Header.Get("Authorization"))
	}
}
