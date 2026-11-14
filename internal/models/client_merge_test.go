package models

import (
	"strings"
	"testing"
)

func TestClientMergeRequestValidation(t *testing.T) {
	for _, r := range []ClientMergeRequest{{}, {TargetID: -1}, {TargetID: 1}, {TargetID: 2, Reason: strings.Repeat("я", 501)}} {
		if r.Validate(1) == nil {
			t.Fatalf("accepted %+v", r)
		}
	}
	if err := (ClientMergeRequest{TargetID: 2, Reason: "Дубликат"}).Validate(1); err != nil {
		t.Fatal(err)
	}
}
