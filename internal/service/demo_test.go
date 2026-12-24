package service

import (
	"context"
	"testing"
	"time"

	"github.com/adrianmross/appkit/actor"
	"github.com/pursuit/pursuit/internal/domain"
	"github.com/pursuit/pursuit/internal/sqlstore"
	"github.com/pursuit/pursuit/internal/sqlstore/sqlstoretest"
)

// A demo opened months after the example data was written still looks current,
// and has rounds, tasks and answers to click on.
func TestDemoSeed(t *testing.T) {
	ctx := context.Background()
	db, err := sqlstore.Open(ctx, sqlstoretest.DSN(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := New(db)
	now := time.Date(2027, 3, 1, 9, 30, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }

	_, act, err := s.CreateDemoSession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ctx = actor.WithActor(ctx, act)
	page, err := s.ListApplications(ctx, domain.ListQuery{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, app := range page.Data {
		if app.AppliedDate != nil {
			if d := *app.AppliedDate; d < "2027-01-20" || d > "2027-03-01" {
				t.Errorf("%s applied %s, want within weeks of %s", app.Company, d, now.Format(time.DateOnly))
			}
		}
		rounds, tasks := 0, 0
		for _, c := range app.Interviews {
			rounds += c.Total
		}
		for _, c := range app.Tasks {
			tasks += c.Total
		}
		if rounds > 0 && tasks > 0 {
			seen[app.Company] = true
		}
	}
	for company := range demoApps(func(int, int) string { return "" }) {
		if !seen[company] {
			t.Errorf("%s has no rounds or no tasks", company)
		}
	}
}
