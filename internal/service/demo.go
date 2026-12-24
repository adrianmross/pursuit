package service

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/pursuit/pursuit/internal/domain"
	"github.com/pursuit/pursuit/internal/seed"
)

// seedNewest is the latest date in the example CSV. A demo moves every date
// so this one lands on today.
var seedNewest = time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)

var isoDate = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)

// recentSeed is the example CSV with its dates moved up to now.
func recentSeed(now time.Time) []byte {
	days := int(now.UTC().Truncate(24*time.Hour).Sub(seedNewest).Hours() / 24)
	return isoDate.ReplaceAllFunc(seed.ApplicationsCSV, func(raw []byte) []byte {
		d, err := time.Parse(time.DateOnly, string(raw))
		if err != nil {
			return raw
		}
		return []byte(d.AddDate(0, 0, days).Format(time.DateOnly))
	})
}

type demoApp struct {
	rounds []InterviewInput
	tasks  []TaskInput
}

// demoApps is what a search in progress looks like, by company. at gives a
// time some days from now, during the working day.
func demoApps(at func(days, hour int) string) map[string]demoApp {
	return map[string]demoApp{
		"Fabrikam": {
			rounds: []InterviewInput{
				{Stage: "screening", Kind: "Recruiter call", Interviewer: "Priya Shah", ScheduledAt: at(-12, 16), Done: true,
					Notes: "## Why are you looking to move?\nI want to own a mobile app end to end, and the team here is small enough for that.\n\n## What are you looking for in pay?\nThe posted range works for me."},
				{Stage: "interviewing", Kind: "Technical interview", Interviewer: "Marcus Lee", ScheduledAt: at(-3, 17), Done: true,
					Notes: "Built a small offline-first list together.\n\n## How do you handle a sync conflict?\nKeep both edits, show the newer one, and let the person choose when they clash."},
				{Stage: "interviewing", Kind: "Onsite loop", ScheduledAt: at(5, 15),
					Notes: "Four conversations, about three hours.\n\n## How is success measured in the first six months?\n"},
			},
			tasks: []TaskInput{
				{Stage: "interviewing", Title: "Prepare a project walkthrough for the onsite", DueAt: at(4, 17)},
				{Stage: "interviewing", Title: "Send Marcus a thank-you note", Done: true},
			},
		},
		"Contoso": {
			rounds: []InterviewInput{
				{Stage: "screening", Kind: "Recruiter call", Interviewer: "Dana Kim", ScheduledAt: at(2, 18), Notes: "## What does the on-call rotation look like?\n"},
			},
			tasks: []TaskInput{{Stage: "screening", Title: "Read the team's incident write-ups", DueAt: at(1, 17)}},
		},
		"Tailspin": {
			rounds: []InterviewInput{
				{Stage: "screening", Kind: "Recruiter call", ScheduledAt: at(-28, 16), Done: true},
				{Stage: "interviewing", Kind: "System design", ScheduledAt: at(-17, 17), Done: true},
				{Stage: "final", Kind: "Hiring manager", ScheduledAt: at(-8, 18), Done: true},
			},
			tasks: []TaskInput{{Title: "Compare the offer with your target pay", DueAt: at(2, 17)}},
		},
	}
}

var demoAnswers = [][2]string{
	{"location", "Remote"},
	{"work_authorization", "Yes"},
	{"visa_sponsorship", "No"},
	{"why_do_you_want_to_work_here", "I like small teams that ship often, and I use the product myself."},
	{"when_can_you_start", "Two weeks after an offer."},
}

// seedDemo fills a demo sandbox: the example applications dated around today,
// with rounds, tasks and saved answers on them.
func (s *Service) seedDemo(ctx context.Context) error {
	now := s.now().UTC()
	if _, err := s.importSeed(ctx, recentSeed(now)); err != nil {
		return err
	}
	page, err := s.ListApplications(ctx, domain.ListQuery{Limit: 50})
	if err != nil {
		return err
	}
	apps := demoApps(func(days, hour int) string {
		return time.Date(now.Year(), now.Month(), now.Day()+days, hour, 0, 0, 0, time.UTC).Format(time.RFC3339)
	})
	for _, app := range page.Data {
		more := apps[app.Company]
		for _, r := range more.rounds {
			if _, err := s.AddInterview(ctx, app.ID, r); err != nil {
				return fmt.Errorf("demo round for %s: %w", app.Company, err)
			}
		}
		for _, t := range more.tasks {
			if _, err := s.AddTask(ctx, app.ID, t); err != nil {
				return fmt.Errorf("demo task for %s: %w", app.Company, err)
			}
		}
	}
	for _, a := range demoAnswers {
		if _, err := s.SetStanding(ctx, a[0], a[1]); err != nil {
			return fmt.Errorf("demo answer %s: %w", a[0], err)
		}
	}
	return nil
}
