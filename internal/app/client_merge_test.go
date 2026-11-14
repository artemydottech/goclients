package app

import (
	"net/http"
	"testing"
)

func TestClientMergeHTTPValidation(t *testing.T) {
	s := newSalon(t)
	base := "/clients/" + itoa(s.clientID)
	for _, body := range []any{map[string]any{}, map[string]any{"target_id": s.clientID}, map[string]any{"target_id": -1}} {
		s.api.expect(http.MethodPost, base+"/merge", body, 400)
	}
	s.api.expect(http.MethodPost, base+"/merge-preview", map[string]any{"target_id": 99999}, 404)
}
