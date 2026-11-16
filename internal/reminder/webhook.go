package reminder

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/artemydottech/goclients/internal/models"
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

func (n *WebhookNotifier) Notify(ctx context.Context, r models.Reminder) error {
	payload := struct {
		AppointmentID int       `json:"appointment_id"`
		CompanyID     int       `json:"company_id"`
		EmployeeID    int       `json:"employee_id"`
		ServiceID     int       `json:"service_id"`
		ClientName    string    `json:"client_name"`
		ClientPhone   string    `json:"client_phone"`
		StartsAt      time.Time `json:"starts_at"`
	}{r.Appointment.ID, r.Appointment.CompanyID, r.Appointment.EmployeeID, r.Appointment.ServiceID, r.ClientName, r.ClientPhone, r.Appointment.StartsAt.UTC()}
	body, err := json.Marshal(payload)
	if err != nil {
		return errors.New("cannot encode reminder payload")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.New("cannot create reminder webhook request")
	}
	stamp := strconv.FormatInt(n.now().Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Reminder-Timestamp", stamp)
	req.Header.Set("X-Reminder-ID", fmt.Sprintf("%d:%s", r.Appointment.ID, r.Appointment.StartsAt.UTC().Format(time.RFC3339Nano)))
	if n.secret != "" {
		mac := hmac.New(sha256.New, []byte(n.secret))
		mac.Write([]byte(stamp + "."))
		mac.Write(body)
		req.Header.Set("X-Reminder-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	response, err := n.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("reminder webhook request failed")
	}
	defer response.Body.Close()
	io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("reminder webhook returned HTTP %d", response.StatusCode)
	}
	return nil
}
