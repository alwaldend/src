package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"slices"
	"time"
)

// reportHTML defines the standalone report's structure and chart.
//
//go:embed report.html.tmpl
var reportHTML string

// themeCSS is the shared application stylesheet compiled by Bazel.
//
//go:embed theme.css
var themeCSS string

// weekDuration is one week of 24-hour days in UTC.
const weekDuration = 7 * 24 * time.Hour

// weekActivity holds pull request events for a UTC week through the cutoff.
type weekActivity struct {
	// Start is the inclusive start of the interval.
	Start time.Time
	// Partial marks a week whose events are counted only through the cutoff.
	Partial bool
	// Opened counts PR creations.
	Opened int
	// Merged counts merges.
	Merged int
	// Closed counts PRs closed without merging.
	Closed int
	// MergeTimes holds the elapsed times for PRs merged this week.
	MergeTimes []time.Duration
}

// MedianMergeTime returns the median elapsed time in hours, or an em dash
// when no PR merged this week.
func (week weekActivity) MedianMergeTime() string {
	if len(week.MergeTimes) == 0 {
		return "—"
	}
	mid := len(week.MergeTimes) / 2
	hours := week.MergeTimes[mid].Hours()
	if len(week.MergeTimes)%2 == 0 {
		hours = (week.MergeTimes[mid-1].Hours() + hours) / 2
	}
	return fmt.Sprintf("%.1f h", hours)
}

// weekStart returns Monday at midnight UTC for the week containing instant.
func weekStart(instant time.Time) time.Time {
	day := instant.UTC().Truncate(24 * time.Hour)
	daysSinceMonday := (int(day.Weekday()) + 6) % 7
	return day.AddDate(0, 0, -daysSinceMonday)
}

// summarize buckets each event by its own date and keeps inactive weeks.
func summarize(pulls []pullRequest, end, cutoff time.Time, count int) []weekActivity {
	start := end.AddDate(0, 0, -7*count)
	weeks := make([]weekActivity, count)
	for index := range weeks {
		weeks[index].Start = start.AddDate(0, 0, 7*index)
		weeks[index].Partial = cutoff.Before(weeks[index].Start.AddDate(0, 0, 7))
	}
	bucket := func(instant time.Time) *weekActivity {
		if instant.Before(start) || !instant.Before(cutoff) || !instant.Before(end) {
			return nil
		}
		return &weeks[instant.Sub(start)/weekDuration]
	}
	for _, pull := range pulls {
		if week := bucket(pull.CreatedAt); week != nil {
			week.Opened++
		}
		if !pull.MergedAt.IsZero() {
			if week := bucket(pull.MergedAt); week != nil {
				week.Merged++
				week.MergeTimes = append(week.MergeTimes, pull.MergedAt.Sub(pull.CreatedAt))
			}
		} else if pull.State == "closed" {
			if week := bucket(pull.ClosedAt); week != nil {
				week.Closed++
			}
		}
	}
	for index := range weeks {
		slices.Sort(weeks[index].MergeTimes)
	}
	return weeks
}

// reportData provides the view with source metadata and weekly measurements.
type reportData struct {
	// Repository is the source repository's owner and name.
	Repository string
	// URL links to the repository.
	URL string
	// Forge is the selected provider.
	Forge string
	// Weeks contains the reporting window in chronological order.
	Weeks []weekActivity
	// Latest is the week containing the report's reference date.
	Latest weekActivity
	// Previous covers the same elapsed period of the previous week.
	Previous weekActivity
	// Cutoff is the exclusive upper bound for observed activity.
	Cutoff time.Time
	// First is the oldest week shown.
	First weekActivity
	// Scale is the largest plotted count, or one for an empty chart.
	Scale int
	// Styles is trusted CSS compiled from repository-owned inputs.
	Styles template.CSS
}

// writeReport renders to a buffer before emitting the complete report.
func writeReport(output io.Writer, repo repository, weeks []weekActivity, previous weekActivity, cutoff time.Time) error {
	scale := 1
	for _, week := range weeks {
		scale = max(scale, week.Opened, week.Merged, week.Closed)
	}
	data := reportData{
		Repository: repo.name,
		URL:        repo.web,
		Forge:      repo.forge,
		Weeks:      weeks,
		Latest:     weeks[len(weeks)-1],
		Previous:   previous,
		Cutoff:     cutoff,
		First:      weeks[0],
		Scale:      scale,
		Styles:     template.CSS(themeCSS),
	}
	view, err := template.New("report").Funcs(template.FuncMap{
		"delta": func(current, previous int) string {
			if current == previous {
				return "0"
			}
			return fmt.Sprintf("%+d", current-previous)
		},
		"percent": func(value, ceiling int) float64 {
			return 100 * float64(value) / float64(ceiling)
		},
	}).Parse(reportHTML)
	if err != nil {
		return fmt.Errorf("parse report template: %w", err)
	}
	var page bytes.Buffer
	if err := view.Execute(&page, data); err != nil {
		return fmt.Errorf("render report template: %w", err)
	}
	if _, err := page.WriteTo(output); err != nil {
		return fmt.Errorf("write report HTML: %w", err)
	}
	return nil
}
