package config

import (
	"testing"
	"time"
)

func TestWebhookConfiguration(t *testing.T) {
	t.Setenv("REMINDER_WEBHOOK_URL", "https://example.com/notify")
	t.Setenv("REMINDER_WEBHOOK_SECRET", "secret")
	t.Setenv("REMINDER_WEBHOOK_TIMEOUT", "2s")
	cfg, err := Load()
	if err != nil || cfg.ReminderWebhookURL != "https://example.com/notify" || cfg.ReminderWebhookTimeout != 2*time.Second {
		t.Fatalf("config: %+v %v", cfg, err)
	}
	for _, value := range []string{"0", "31s", "bad"} {
		t.Setenv("REMINDER_WEBHOOK_TIMEOUT", value)
		if _, err := Load(); err == nil {
			t.Fatal(value)
		}
	}
}
