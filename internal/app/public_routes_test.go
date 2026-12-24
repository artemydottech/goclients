package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicOnlyExcludesAdministrativeRoutes(t *testing.T) {
	full := New(nil, Options{DebugEndpoints: true}).(*http.ServeMux)
	public := New(nil, Options{PublicOnly: true, DebugEndpoints: true}).(*http.ServeMux)
	for _, pattern := range []string{
		"POST /users",
		"GET /users",
		"GET /users/{id}",
		"DELETE /users/{id}",
		"POST /companies",
		"GET /companies",
		"GET /companies/{id}",
		"GET /companies/{id}/booking-policy",
		"PUT /companies/{id}/booking-policy",
		"GET /companies/{id}/report",
		"GET /companies/{id}/report/export",
		"PUT /companies/{id}",
		"DELETE /companies/{id}",
		"POST /employees",
		"GET /employees",
		"GET /employees/{id}",
		"PUT /employees/{id}",
		"DELETE /employees/{id}",
		"POST /services",
		"GET /services",
		"GET /services/{id}",
		"PUT /services/{id}",
		"DELETE /services/{id}",
		"PUT /employees/{id}/services",
		"GET /employees/{id}/services",
		"GET /services/{id}/employees",
		"POST /clients",
		"GET /clients",
		"GET /clients/search",
		"GET /clients/export",
		"GET /clients/{id}",
		"POST /clients/{id}/merge-preview",
		"POST /clients/{id}/merge",
		"GET /clients/{id}/merges",
		"GET /clients/{id}/tags",
		"PUT /clients/{id}/tags",
		"PUT /clients/{id}",
		"DELETE /clients/{id}",
		"GET /clients/{id}/stats",
		"POST /appointments",
		"GET /appointments",
		"GET /appointments/search",
		"GET /appointments/export",
		"GET /appointments/{id}",
		"GET /appointments/{id}/reminder",
		"GET /appointments/{id}/reminder/attempts",
		"POST /appointments/{id}/reminder/retry",
		"GET /appointments/{id}/payments",
		"POST /appointments/{id}/payments",
		"POST /payments/{id}/refund",
		"GET /payments/{id}",
		"GET /appointments/{id}/history",
		"PUT /appointments/{id}/status",
		"PUT /appointments/{id}/comment",
		"PUT /appointments/{id}/time",
		"DELETE /appointments/{id}",
		"PUT /employees/{id}/schedule",
		"GET /employees/{id}/schedule",
		"GET /services/{id}/availability",
		"POST /employees/{id}/time-off",
		"GET /employees/{id}/time-off",
		"DELETE /time-off/{id}",
		"GET /debug/vars",
		"GET /debug/pprof/",
		"GET /debug/pprof/cmdline",
		"GET /debug/pprof/profile",
		"GET /debug/pprof/symbol",
		"GET /debug/pprof/trace",
	} {
		t.Run(pattern, func(t *testing.T) {
			method, path, _ := strings.Cut(pattern, " ")
			req := httptest.NewRequest(method, strings.ReplaceAll(path, "{id}", "1"), nil)
			if _, got := full.Handler(req); got != pattern {
				t.Fatalf("full API matched %q, want %q", got, pattern)
			}
			if _, got := public.Handler(req); got != "" {
				t.Fatalf("public API exposed %q", got)
			}
			res := httptest.NewRecorder()
			public.ServeHTTP(res, req)
			if res.Code != http.StatusNotFound {
				t.Fatalf("public response: %d", res.Code)
			}
		})
	}
}

func TestPublicOnlyHealth(t *testing.T) {
	api := client{t: t, base: testServer(t, testDB(t), Options{PublicOnly: true}).URL}
	api.expect("GET", "/healthz", nil, 200)
	api.expect("GET", "/readyz", nil, 200)
}

func TestPublicOnlyBooking(t *testing.T) {
	db := testDB(t)
	s := seedSalon(t, client{t: t, base: testServer(t, db, Options{}).URL})
	guest := s
	guest.api.base = testServer(t, db, Options{PublicOnly: true}).URL
	if !hasSlot(guest.slots(), s.at(10, 0)) {
		t.Fatal("missing initial slot")
	}
	id := guest.api.create("/bookings", publicInput(s))
	if hasSlot(guest.slots(), s.at(10, 0)) {
		t.Fatal("reserved slot still available")
	}
	path := "/appointments/" + itoa(id)
	guest.api.expect("GET", path, nil, 404)
	s.api.expect("GET", path, nil, 200)
}
