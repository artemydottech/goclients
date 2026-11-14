package repository

import (
	"context"
	"testing"

	"github.com/artemydottech/goclients/internal/models"
)

func mergeFixture(t *testing.T) (reminderFixture, *ClientRepository, int) {
	t.Helper()
	f := newReminderFixture(t)
	r := NewClientRepository(f.db)
	id, err := r.Create(context.Background(), models.Client{CompanyID: f.companyID, Name: "Target", Phone: "79992222222"})
	if err != nil {
		t.Fatal(err)
	}
	return f, r, int(id)
}

func TestMergePreviewLeavesClientsUnchanged(t *testing.T) {
	f, r, target := mergeFixture(t)
	ctx := context.Background()
	if err := r.ReplaceClientTags(ctx, f.clientID, []string{"vip"}); err != nil {
		t.Fatal(err)
	}
	p, err := r.PreviewMerge(ctx, f.clientID, target)
	if err != nil || p.Source.ID != f.clientID || p.Target.ID != target || len(p.TagsToAdd) != 1 {
		t.Fatalf("preview: %+v %v", p, err)
	}
	if _, err := r.GetClientById(ctx, f.clientID); err != nil {
		t.Fatal("preview deleted source")
	}
}
