package model

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ical-parse/internal/lexer"
)

// DateTime holds a parsed iCalendar date or date-time value.
type DateTime struct {
	Time    time.Time
	HasTime bool // false => DATE only (value type DATE)
	UTC     bool // value carried a trailing Z
}

// VEvent is a parsed VCALENDAR VEVENT component.
type VEvent struct {
	UID         string
	Summary     string
	DTStart     DateTime
	DTEnd       DateTime
	Duration    time.Duration
	HasDuration bool
	RRULE       string
}

// ParseEvents parses all VEVENT components from RFC 5545 calendar data.
// Malformed structure or invalid dates/durations yield an error.
func ParseEvents(data []byte) ([]VEvent, error) {
	lines, err := lexer.Tokenize(data)
	if err != nil {
		return nil, err
	}
	var events []VEvent
	var cur *VEvent
	inEvent := false
	for _, cl := range lines {
		name := strings.ToUpper(cl.Name)
		switch name {
		case "BEGIN":
			switch strings.ToUpper(cl.Value) {
			case "VEVENT":
				if inEvent {
					return nil, errors.New("nested VEVENT not allowed")
				}
				cur = &VEvent{}
				inEvent = true
			}
		case "END":
			switch strings.ToUpper(cl.Value) {
			case "VEVENT":
				if !inEvent || cur == nil {
					return nil, errors.New("END:VEVENT without matching BEGIN")
				}
				if err := finalizeEvent(cur); err != nil {
					return nil, err
				}
				events = append(events, *cur)
				cur = nil
				inEvent = false
			}
		default:
			if inEvent && cur != nil {
				if err := applyLine(cur, cl); err != nil {
					return nil, err
				}
			}
		}
	}
	if inEvent && cur != nil {
		return nil, errors.New("unterminated VEVENT (missing END:VEVENT)")
	}
	return events, nil
}

func applyLine(ev *VEvent, cl lexer.ContentLine) error {
	name := strings.ToUpper(cl.Name)
	switch name {
	case "UID":
		ev.UID = cl.Value
	case "SUMMARY":
		ev.Summary = cl.Value
	case "DTSTART":
		dt, err := parseDateTime(cl)
		if err != nil {
			return fmt.Errorf("DTSTART: %w", err)
		}
		ev.DTStart = dt
	case "DTEND":
		dt, err := parseDateTime(cl)
		if err != nil {
			return fmt.Errorf("DTEND: %w", err)
		}
		ev.DTEnd = dt
	case "DURATION":
		d, err := parseDuration(cl.Value)
		if err != nil {
			return fmt.Errorf("DURATION: %w", err)
		}
		ev.Duration = d
		ev.HasDuration = true
	case "RRULE":
		ev.RRULE = cl.Value
	}
	return nil
}

func finalizeEvent(ev *VEvent) error {
	if ev.DTStart.Time.IsZero() {
		return errors.New("VEVENT missing DTSTART")
	}
	if ev.HasDuration {
		ev.DTEnd = DateTime{
			Time:    ev.DTStart.Time.Add(ev.Duration),
			HasTime: ev.DTStart.HasTime,
			UTC:     ev.DTStart.UTC,
		}
	} else if ev.DTEnd.Time.IsZero() {
		ev.DTEnd = ev.DTStart
	}
	return nil
}

// parseDateTime parses an RFC 5545 DATE or DATE-TIME value.
func parseDateTime(cl lexer.ContentLine) (DateTime, error) {
	v := cl.Value
	if len(v) == 8 {
		t, err := time.Parse("20060102", v)
		if err != nil {
			return DateTime{}, err
		}
		return DateTime{Time: t, HasTime: false}, nil
	}
	if strings.HasSuffix(v, "Z") {
		t, err := time.Parse("20060102T150405Z", v)
		if err != nil {
			return DateTime{}, err
		}
		return DateTime{Time: t.UTC(), HasTime: true, UTC: true}, nil
	}
	loc := time.UTC
	for _, p := range cl.Params {
		if strings.EqualFold(p.Name, "TZID") && len(p.Values) > 0 {
			if l, err := time.LoadLocation(p.Values[0]); err == nil {
				loc = l
			}
		}
	}
	t, err := time.ParseInLocation("20060102T150405", v, loc)
	if err != nil {
		// tolerate missing seconds
		t2, err2 := time.ParseInLocation("20060102T1504", v, loc)
		if err2 != nil {
			return DateTime{}, err
		}
		t = t2
	}
	return DateTime{Time: t, HasTime: true}, nil
}

// parseDuration parses an RFC 5545 DURATION value (e.g. P1W, P1DT2H, PT30M).
func parseDuration(s string) (time.Duration, error) {
	if len(s) < 2 || s[0] != 'P' {
		return 0, fmt.Errorf("invalid DURATION %q", s)
	}
	rest := s[1:]
	if rest == "" {
		return 0, fmt.Errorf("invalid DURATION %q", s)
	}
	if rest[len(rest)-1] == 'W' {
		n, err := strconv.Atoi(rest[:len(rest)-1])
		if err != nil {
			return 0, err
		}
		if n < 0 {
			return 0, fmt.Errorf("negative DURATION %q", s)
		}
		return time.Duration(n) * 7 * 24 * time.Hour, nil
	}
	var total time.Duration
	datePart := rest
	timePart := ""
	if idx := strings.IndexByte(rest, 'T'); idx >= 0 {
		datePart = rest[:idx]
		timePart = rest[idx+1:]
	}
	if datePart != "" {
		if !strings.HasSuffix(datePart, "D") {
			return 0, fmt.Errorf("invalid DURATION date part %q", datePart)
		}
		n, err := strconv.Atoi(datePart[:len(datePart)-1])
		if err != nil {
			return 0, err
		}
		total += time.Duration(n) * 24 * time.Hour
	}
	if timePart != "" {
		rem := timePart
		for rem != "" {
			i := 0
			for i < len(rem) && rem[i] >= '0' && rem[i] <= '9' {
				i++
			}
			if i >= len(rem) {
				return 0, fmt.Errorf("invalid DURATION time part %q", timePart)
			}
			unit := rem[i]
			n, err := strconv.Atoi(rem[:i])
			if err != nil {
				return 0, err
			}
			switch unit {
			case 'H':
				total += time.Duration(n) * time.Hour
			case 'M':
				total += time.Duration(n) * time.Minute
			case 'S':
				total += time.Duration(n) * time.Second
			default:
				return 0, fmt.Errorf("invalid DURATION unit %q", unit)
			}
			rem = rem[i+1:]
		}
	}
	return total, nil
}
