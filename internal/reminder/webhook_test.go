package reminder

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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
