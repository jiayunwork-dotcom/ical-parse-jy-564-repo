package recur

import (
	"testing"
	"time"

	"ical-parse/internal/model"
)

func ev(start time.Time, rrule string) model.VEvent {
	return model.VEvent{
		UID:     "u",
		DTStart: model.DateTime{Time: start, HasTime: true, UTC: true},
		RRULE:   rrule,
	}
}

func TestExpandDaily(t *testing.T) {
	start := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	e := ev(start, "FREQ=DAILY;COUNT=5")
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	out, err := Expand(e, from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 5 {
		t.Fatalf("expected 5 occurrences, got %d", len(out))
	}
	for i, o := range out {
		want := start.AddDate(0, 0, i)
		if !o.Equal(want) {
			t.Fatalf("occ %d = %v, want %v", i, o, want)
		}
	}
}

func TestExpandWeekly(t *testing.T) {
	start := time.Date(2026, 1, 4, 10, 0, 0, 0, time.UTC)
	e := ev(start, "FREQ=WEEKLY;INTERVAL=2;UNTIL=20260201T000000Z")
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	out, err := Expand(e, from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("expected 2 occurrences, got %d (%v)", len(out), out)
	}
	if out[1].Sub(out[0]) != 14*24*time.Hour {
		t.Fatalf("expected 14-day spacing, got %v", out[1].Sub(out[0]))
	}
}

func TestExpandMonthly(t *testing.T) {
	start := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	e := ev(start, "FREQ=MONTHLY;COUNT=3")
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	out, err := Expand(e, from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("expected 3 occurrences, got %d", len(out))
	}
	for i, o := range out {
		want := time.Date(2026, time.Month(1+i), 15, 12, 0, 0, 0, time.UTC)
		if !o.Equal(want) {
			t.Fatalf("occ %d = %v, want %v", i, o, want)
		}
	}
}

func TestExpandCount(t *testing.T) {
	start := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	e := ev(start, "FREQ=DAILY;COUNT=3")
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	out, err := Expand(e, from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("expected 3 occurrences, got %d", len(out))
	}
}

func TestExpandUntil(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	e := ev(start, "FREQ=DAILY;UNTIL=20260105T000000Z")
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	out, err := Expand(e, from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Jan 1..5 at 00:00 are <= UNTIL (inclusive); Jan 6 is excluded.
	if len(out) != 5 {
		t.Fatalf("expected 5 occurrences, got %d (%v)", len(out), out)
	}
}

func TestExpandUnsupportedFreq(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	e := ev(start, "FREQ=YEARLY;COUNT=2")
	if _, err := Expand(e, start, start); err == nil {
		t.Fatalf("expected error for unsupported FREQ=YEARLY")
	}
}

func TestExpandNoRRULE(t *testing.T) {
	start := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	e := ev(start, "")
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	out, err := Expand(e, from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 occurrence, got %d", len(out))
	}
}

func TestExpandWindow(t *testing.T) {
	start := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	e := ev(start, "FREQ=DAILY")
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)
	out, err := Expand(e, from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 5 {
		t.Fatalf("expected 5 occurrences in window, got %d (%v)", len(out), out)
	}
}
