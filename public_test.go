package hikyak_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/artisanscompany/hikyak-sdk-go"
)

func TestSendFromPublicModule(t *testing.T) {
	const token = "synthetic-server-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/email" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("X-Postmark-Server-Token") != token || r.Header.Get("X-Hikyak-Idempotency-Key") != "example-send-001" {
			t.Error("unexpected authentication or idempotency header")
		}
		var email hikyak.Email
		if err := json.NewDecoder(r.Body).Decode(&email); err != nil {
			t.Errorf("invalid email JSON %v", err)
		}
		if email.To != "reader@example.com" || email.TextBody != "Hello" {
			t.Error("unexpected email payload")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ErrorCode":0,"MessageID":"example-message"}`))
	}))
	defer server.Close()

	client, err := hikyak.New(hikyak.Config{ServerToken: token, BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Send(t.Context(), hikyak.Email{
		Envelope: hikyak.Envelope{From: "sender@example.com", To: "reader@example.com"},
		TextBody: "Hello",
	}, "example-send-001")
	if err != nil {
		t.Fatal(err)
	}
	if result.MessageID != "example-message" {
		t.Errorf("unexpected message ID %q", result.MessageID)
	}
}

func TestVerifyWebhookFromPublicModule(t *testing.T) {
	const key = "sdk-vector-secret"
	body := []byte(`{"RecordType":"Delivery","MessageID":"abc"}`)
	headers := http.Header{}
	headers.Set(hikyak.WebhookSignatureHeader, "t=1752235200,v1=c30e74f2e06b9979c4183802a2fa40b13b6ab016fbd3061ddc5acc4802be464a")
	options := hikyak.WebhookOptions{Now: time.Unix(1752235200, 0)}
	if !hikyak.VerifyWebhook(key, headers, body, options) {
		t.Fatal("valid webhook signature was rejected")
	}
	if hikyak.VerifyWebhook(key, headers, append(body, ' '), options) {
		t.Fatal("modified webhook body was accepted")
	}
}
