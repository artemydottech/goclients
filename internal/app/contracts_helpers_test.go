package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func contractText(value string, count int) string { return strings.Repeat(value, count) }

func contractError(t *testing.T, raw []byte) {
	t.Helper()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || strings.TrimSpace(body.Error) == "" {
		t.Fatalf("expected actionable JSON error, got %s: %v", raw, err)
	}
}

func contractUnchanged(t *testing.T, before, after []byte) {
	t.Helper()
	var a, b any
	if err := json.Unmarshal(before, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(after, &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("rejected write changed persisted state: before=%s after=%s", before, after)
	}
}

func contractCatalogBody(resource string, company int) map[string]any {
	body := map[string]any{"name": "Original", "company_id": company}
	switch resource {
	case "companies":
		delete(body, "company_id")
		body["timezone"] = "UTC"
	case "employees":
		body["surname"] = "Surname"
	case "services":
		body["duration"] = 60
		body["price"] = 1000
	case "clients":
		body["phone"] = "79990000001"
	}
	return body
}

func assertCatalogRejected(t *testing.T, resource, method string, patch map[string]any) {
	t.Helper()
	api := newClient(t)
	company := newCompany(t, api)
	path := "/" + resource
	original := contractCatalogBody(resource, company)
	id := api.create(path, original)
	readPath := path + "/" + itoa(id)
	before := api.expect("GET", readPath, nil, 200)
	listBefore := api.expect("GET", path, nil, 200)
	body := contractCatalogBody(resource, company)
	for key, value := range patch {
		body[key] = value
	}
	if method == "PUT" {
		path = readPath
	}
	raw := api.expect(method, path, body, 400)
	contractError(t, raw)
	contractUnchanged(t, before, api.expect("GET", readPath, nil, 200))
	contractUnchanged(t, listBefore, api.expect("GET", "/"+resource, nil, 200))
}

func assertCatalogRoundTrip(t *testing.T, resource, field string, value, want any) {
	t.Helper()
	api := newClient(t)
	company := newCompany(t, api)
	body := contractCatalogBody(resource, company)
	body[field] = value
	id := api.create("/"+resource, body)
	path := "/" + resource + "/" + itoa(id)
	raw := api.expect("GET", path, nil, 200)
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var expected any
	if err := json.Unmarshal(encoded, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got[field], expected) {
		t.Fatalf("%s = %#v, want %#v", field, got[field], expected)
	}
	api.expect("PUT", path, body, 204)
	contractUnchanged(t, raw, api.expect("GET", path, nil, 200))
}

func assertQueryRejected(t *testing.T, path string) {
	t.Helper()
	api := newClient(t)
	contractError(t, api.expect("GET", path, nil, 400))
}

func contractRaw(t *testing.T, api client, method, path, body string) []byte {
	t.Helper()
	req, err := http.NewRequest(method, api.base+path, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 400 {
		t.Fatalf("%s %s = %d, want 400: %s", method, path, response.StatusCode, raw)
	}
	if response.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("error content type: %s", response.Header.Get("Content-Type"))
	}
	contractError(t, raw)
	return raw
}

func assertMalformedWrite(t *testing.T, method, route, body string) {
	t.Helper()
	s := newSalon(t)
	appointment := s.mustBook(s.at(10, 0))
	replace := strings.NewReplacer("{company}", itoa(s.companyID), "{client}", itoa(s.clientID), "{employee}", itoa(s.employeeID), "{service}", itoa(s.serviceID), "{appointment}", itoa(appointment))
	path := replace.Replace(route)
	watches := []string{"/companies", "/employees", "/clients", "/services", "/appointments", "/employees/" + itoa(s.employeeID) + "/schedule", "/employees/" + itoa(s.employeeID) + "/services", "/employees/" + itoa(s.employeeID) + "/time-off", "/clients/" + itoa(s.clientID) + "/tags", "/companies/" + itoa(s.companyID) + "/booking-policy", "/appointments/" + itoa(appointment) + "/payments"}
	before := make([][]byte, len(watches))
	for i, watch := range watches {
		before[i] = s.api.expect("GET", watch, nil, 200)
	}
	contractRaw(t, s.api, method, path, body)
	for i, watch := range watches {
		contractUnchanged(t, before[i], s.api.expect("GET", watch, nil, 200))
	}
}

func assertTagsRejected(t *testing.T, tags any) {
	t.Helper()
	s := newSalon(t)
	path := "/clients/" + itoa(s.clientID) + "/tags"
	s.api.expect("PUT", path, map[string]any{"tags": []string{"retained"}}, 204)
	before := s.api.expect("GET", path, nil, 200)
	contractError(t, s.api.expect("PUT", path, map[string]any{"tags": tags}, 400))
	contractUnchanged(t, before, s.api.expect("GET", path, nil, 200))
}

func assertPolicyRejected(t *testing.T, patch map[string]any) {
	t.Helper()
	api := newClient(t)
	id := newCompany(t, api)
	path := "/companies/" + itoa(id) + "/booking-policy"
	api.expect("PUT", path, policyBody(30, 60, 120, 90), 204)
	before := api.expect("GET", path, nil, 200)
	body := policyBody(30, 60, 120, 90)
	for key, value := range patch {
		body[key] = value
	}
	contractError(t, api.expect("PUT", path, body, 400))
	contractUnchanged(t, before, api.expect("GET", path, nil, 200))
}

func assertPaymentRejected(t *testing.T, patch map[string]any) {
	t.Helper()
	s := newSalon(t)
	id := s.mustBook(s.at(10, 0))
	path := "/appointments/" + itoa(id) + "/payments"
	before := s.api.expect("GET", path, nil, 200)
	body := map[string]any{"amount_minor": 100, "method": "cash"}
	for key, value := range patch {
		body[key] = value
	}
	contractError(t, s.api.expect("POST", path, body, 400))
	contractUnchanged(t, before, s.api.expect("GET", path, nil, 200))
}
