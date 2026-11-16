package reminder

import (
	"errors"
	"net/http"
	"net/url"
	"time"
)

type WebhookNotifier struct {
	endpoint, secret string
	client           *http.Client
	now              func() time.Time
}

func ValidateWebhookURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Fragment != "" {
		return errors.New("reminder webhook must be an absolute HTTP(S) URL without credentials or fragment")
	}
	return nil
}

func NewWebhookNotifier(endpoint, secret string, timeout time.Duration) (*WebhookNotifier, error) {
	if err := ValidateWebhookURL(endpoint); err != nil {
		return nil, err
	}
	if timeout <= 0 || timeout > 30*time.Second {
		return nil, errors.New("webhook timeout must be positive and at most 30s")
	}
	return &WebhookNotifier{endpoint: endpoint, secret: secret, now: time.Now, client: &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
