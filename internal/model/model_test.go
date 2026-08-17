package model

import (
	"testing"
	"time"

	"ical-parse/internal/lexer"
)

const sampleICS = `BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//ical-parse//EN
BEGIN:VEVENT
UID:daily-1
SUMMARY:Daily Standup
DTSTART:20260101T090000Z
DTEND:20260101T091500Z
RRULE:FREQ=DAILY;COUNT=5
END:VEVENT
BEGIN:VEVENT
UID:dateonly-2
SUMMARY:All Day
DTSTART;VALUE=DATE:20260210
DTEND;VALUE=DATE:20260211
END:VEVENT
END:VCALENDAR
`

func TestParseEventsBasic(t *testing.T) {
	events, err := ParseEvents([]byte(sampleICS))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].UID != "daily-1" || events[0].Summary != "Daily Standup" {
		t.Fatalf("unexpected first event: %#v", events[0])
	}
	if events[0].RRULE != "FREQ=DAILY;COUNT=5" {
		t.Fatalf("unexpected RRULE: %q", events[0].RRULE)
	}
	start := events[0].DTStart.Time.UTC()
	if start.Hour() != 9 || start.Day() != 1 || start.Month() != time.January {
		t.Fatalf("unexpected DTSTART: %v", start)
	}
}

func TestParseEventsDateOnly(t *testing.T) {
	events, err := ParseEvents([]byte(sampleICS))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ev := events[1]
	if ev.DTStart.HasTime {
		t.Fatalf("expected date-only DTSTART")
	}
	if ev.DTStart.Time.Day() != 10 || ev.DTStart.Time.Month() != time.February {
		t.Fatalf("unexpected date-only start: %v", ev.DTStart.Time)
	}
}

func TestParseDateTime(t *testing.T) {
	cl, err := lexer.ParseLine("DTSTART:20260315T120000Z")
	if err != nil {
		t.Fatalf("parse line error: %v", err)
	}
	dt, err := parseDateTime(cl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !dt.HasTime || !dt.UTC {
		t.Fatalf("expected UTC date-time, got %#v", dt)
	}
}

func TestParseDuration(t *testing.T) {
	cases := map[string]time.Duration{
		"P1W":    7 * 24 * time.Hour,
		"P1DT2H": 26 * time.Hour,
		"PT30M":  30 * time.Minute,
	}
	for in, want := range cases {
		got, err := parseDuration(in)
		if err != nil {
			t.Fatalf("parseDuration(%q) error: %v", in, err)
		}
		if got != want {
			t.Fatalf("parseDuration(%q) = %v, want %v", in, got, want)
		}
	}
	if _, err := parseDuration("bad"); err == nil {
		t.Fatalf("expected error for malformed duration")
	}
}

func TestParseEventsMissingDTStart(t *testing.T) {
	data := []byte("BEGIN:VEVENT\nUID:x\nEND:VEVENT\n")
	if _, err := ParseEvents(data); err == nil {
		t.Fatalf("expected error for missing DTSTART")
	}
}

func TestParseEventsBothDurationAndEnd(t *testing.T) {
	data := []byte("BEGIN:VEVENT\nUID:x\nDTSTART:20260101T000000Z\nDTEND:20260101T010000Z\nDURATION:PT1H\nEND:VEVENT\n")
	if _, err := ParseEvents(data); err == nil {
		t.Fatalf("expected error when both DTEND and DURATION present")
	}
}
