package reminder

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWebhookSignsExactPayloadAndSetsStableDeliveryID(t *testing.T) {
	var firstID string
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		mac := hmac.New(sha256.New, []byte("secret"))
		mac.Write([]byte(r.Header.Get("X-Reminder-Timestamp") + "."))
		mac.Write(body)
		if r.Header.Get("X-Reminder-Signature") != "sha256="+hex.EncodeToString(mac.Sum(nil)) {
			t.Error("signature mismatch")
		}
		if !strings.Contains(string(body), `"appointment_id":7`) || r.Method != "POST" {
			t.Error(string(body))
		}
		if calls == 0 {
			firstID = r.Header.Get("X-Reminder-ID")
		} else if firstID != r.Header.Get("X-Reminder-ID") {
			t.Error("unstable delivery id")
		}
		calls++
		w.WriteHeader(204)
	}))
	defer server.Close()
	n, err := NewWebhookNotifier(server.URL, "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := n.Notify(context.Background(), reminderFor(7)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWebhookRejectsRedirectsErrorsAndCancelledRequests(t *testing.T) {
	for _, code := range []int{302, 400, 503} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", "/other")
			w.WriteHeader(code)
		}))
		n, err := NewWebhookNotifier(server.URL, "", time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if err := n.Notify(context.Background(), reminderFor(1)); err == nil {
			t.Fatalf("accepted %d", code)
		}
		server.Close()
	}
	n, err := NewWebhookNotifier("https://example.invalid", "", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := n.Notify(ctx, reminderFor(1)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, raw := range []string{"ftp://host", "/relative", "https://user:pass@host", "https://host/#fragment"} {
		if _, err := NewWebhookNotifier(raw, "", time.Second); err == nil {
			t.Fatal(raw)
		}
	}
}
