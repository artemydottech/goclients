package repository

import (
	"context"
	"errors"
	"testing"
	"time"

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

func TestMergePreservesAppointmentsAndTargetContacts(t *testing.T) {
	f, r, target := mergeFixture(t)
	ctx := context.Background()
	id := f.book(t, time.Now().Add(time.Hour), models.AppointmentPending)
	result, err := r.Merge(ctx, f.clientID, models.ClientMergeRequest{TargetID: target})
	if err != nil || result.AppointmentsMoved != 1 {
		t.Fatalf("merge: %+v %v", result, err)
	}
	a, err := f.repo.GetAppointmentById(ctx, id)
	if err != nil || a.ClientID != target {
		t.Fatalf("lost appointment: %+v %v", a, err)
	}
	c, err := r.GetClientById(ctx, target)
	if err != nil || c.Phone != "79992222222" || c.Name != "Target" {
		t.Fatalf("target overwritten: %+v %v", c, err)
	}
	if _, err := r.GetClientById(ctx, f.clientID); !errors.Is(err, models.ErrNotFound) {
		t.Fatal(err)
	}
}
