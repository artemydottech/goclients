package repository

import (
	"context"
	"errors"
	"sync"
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

func TestMergeUnionsTagsAndPreservesSourceContactSnapshot(t *testing.T) {
	f, r, target := mergeFixture(t)
	ctx := context.Background()
	if err := r.ReplaceClientTags(ctx, f.clientID, []string{"new", "vip"}); err != nil {
		t.Fatal(err)
	}
	if err := r.ReplaceClientTags(ctx, target, []string{"vip"}); err != nil {
		t.Fatal(err)
	}
	result, err := r.Merge(ctx, f.clientID, models.ClientMergeRequest{TargetID: target, Reason: "duplicate"})
	if err != nil || result.TagsAdded != 1 {
		t.Fatalf("union: %+v %v", result, err)
	}
	tags, err := r.GetClientTags(ctx, target)
	if err != nil || len(tags) != 2 {
		t.Fatalf("tags: %+v %v", tags, err)
	}
	events, err := r.GetMergeHistory(ctx, target, models.Page{})
	if err != nil || len(events) != 1 || events[0].Source.Phone != "79990000000" || events[0].Reason != "duplicate" {
		t.Fatalf("audit: %+v %v", events, err)
	}
}

func TestConcurrentMergeRetriesReturnOneAuditRecord(t *testing.T) {
	f, r, target := mergeFixture(t)
	var wg sync.WaitGroup
	ids := make(chan int64, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := r.Merge(context.Background(), f.clientID, models.ClientMergeRequest{TargetID: target})
			if err != nil {
				t.Error(err)
				return
			}
			ids <- result.ID
		}()
	}
	wg.Wait()
	close(ids)
	var first int64
	for id := range ids {
		if first == 0 {
			first = id
		}
		if id != first {
			t.Fatalf("different merge ids: %d %d", first, id)
		}
	}
	events, err := r.GetMergeHistory(context.Background(), target, models.Page{})
	if err != nil || len(events) != 1 {
		t.Fatalf("duplicates: %+v %v", events, err)
	}
}

func TestMergeFailureRollsBackMovedAppointments(t *testing.T) {
	f, r, target := mergeFixture(t)
	ctx := context.Background()
	id := f.book(t, time.Now().Add(time.Hour), models.AppointmentPending)
	if _, err := f.db.ExecContext(ctx, `CREATE TRIGGER reject_merge BEFORE INSERT ON client_merges BEGIN SELECT RAISE(ABORT,'merge audit failed'); END;`); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Merge(ctx, f.clientID, models.ClientMergeRequest{TargetID: target}); err == nil {
		t.Fatal("expected rollback")
	}
	a, err := f.repo.GetAppointmentById(ctx, id)
	if err != nil || a.ClientID != f.clientID {
		t.Fatalf("partial move: %+v %v", a, err)
	}
	if _, err := r.GetClientById(ctx, f.clientID); err != nil {
		t.Fatal(err)
	}
}

func TestMergeRejectsCrossCompanyTargetsAndCancelledContexts(t *testing.T) {
	f, r, _ := mergeFixture(t)
	ctx := context.Background()
	company, err := NewCompanyRepository(f.db).Create(ctx, models.Company{Name: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	target, err := r.Create(ctx, models.Client{CompanyID: int(company), Name: "Other", Phone: "79994444444"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Merge(ctx, f.clientID, models.ClientMergeRequest{TargetID: int(target)}); err == nil {
		t.Fatal("cross-company merge")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := r.PreviewMerge(cancelled, f.clientID, int(target)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestMergeHistoryPagingAndTagLimits(t *testing.T) {
	f, r, target := mergeFixture(t)
	ctx := context.Background()
	tags := []string{}
	for i := 0; i < 20; i++ {
		tags = append(tags, string(rune('a'+i)))
	}
	if err := r.ReplaceClientTags(ctx, target, tags); err != nil {
		t.Fatal(err)
	}
	if err := r.ReplaceClientTags(ctx, f.clientID, []string{"extra"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.PreviewMerge(ctx, f.clientID, target); err == nil {
		t.Fatal("tag limit ignored")
	}
	if err := r.ReplaceClientTags(ctx, f.clientID, []string{}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Merge(ctx, f.clientID, models.ClientMergeRequest{TargetID: target}); err != nil {
		t.Fatal(err)
	}
	events, err := r.GetMergeHistory(ctx, target, models.Page{Limit: 1, Offset: 1})
	if err != nil || len(events) != 0 {
		t.Fatalf("page: %+v %v", events, err)
	}
}

func TestDeletingMergeTargetCleansAuditWithoutForeignLeaks(t *testing.T) {
	f, r, target := mergeFixture(t)
	ctx := context.Background()
	if _, err := r.Merge(ctx, f.clientID, models.ClientMergeRequest{TargetID: target}); err != nil {
		t.Fatal(err)
	}
	events, err := r.GetMergeHistory(ctx, target+999, models.Page{})
	if err != nil || len(events) != 0 {
		t.Fatalf("foreign history: %+v %v", events, err)
	}
	if err := r.DeleteClientById(ctx, target); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := f.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM client_merges").Scan(&n); err != nil || n != 0 {
		t.Fatalf("cascade: %d %v", n, err)
	}
}

func TestChainedMergesKeepAllSourceContacts(t *testing.T) {
	f, r, target := mergeFixture(t)
	ctx := context.Background()
	if _, err := r.Merge(ctx, f.clientID, models.ClientMergeRequest{TargetID: target}); err != nil {
		t.Fatal(err)
	}
	next, err := r.Create(ctx, models.Client{CompanyID: f.companyID, Name: "Final", Phone: "79995555555"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Merge(ctx, target, models.ClientMergeRequest{TargetID: int(next)}); err != nil {
		t.Fatal(err)
	}
	events, err := r.GetMergeHistory(ctx, int(next), models.Page{})
	if err != nil || len(events) != 2 {
		t.Fatalf("lost original contacts: %+v %v", events, err)
	}
}
