package recur

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ical-parse/internal/model"
)

// Expand returns the occurrence start times of ev that fall within the
// inclusive-or-exclusive window [from, to]. Only the restricted RRULE subset is
// supported: FREQ=DAILY|WEEKLY|MONTHLY, INTERVAL, and COUNT or UNTIL.
// Unsupported FREQ values (e.g. YEARLY, HOURLY) yield an error.
func Expand(ev model.VEvent, from, to time.Time) ([]time.Time, error) {
	f := from.UTC()
	t := to.UTC()
	start := ev.DTStart.Time.UTC()

	if ev.RRULE == "" {
		if !start.Before(f) && !start.After(t) {
			return []time.Time{start}, nil
		}
		return nil, nil
	}

	freq, interval, count, until, err := parseRRULE(ev.RRULE)
	if err != nil {
		return nil, err
	}

	var result []time.Time
	n := 0
	occ := start
	for {
		if until != nil && occ.After(*until) {
			break
		}
		if count >= 0 && n >= count {
			break
		}
		if until == nil && count < 0 && occ.After(t) {
			break
		}
		if !occ.Before(f) && !occ.After(t) {
			result = append(result, occ)
		}
		n++
		occ = advance(occ, freq, interval)
	}
	return result, nil
}

// parseRRULE parses the restricted RRULE subset.
func parseRRULE(s string) (freq string, interval int, count int, until *time.Time, err error) {
	count = -1
	interval = 1
	parts := strings.Split(s, ";")
	for _, p := range parts {
		if p == "" {
			continue
		}
		eq := strings.IndexByte(p, '=')
		if eq < 0 {
			return "", 0, 0, nil, fmt.Errorf("malformed RRULE part %q", p)
		}
		key := strings.ToUpper(p[:eq])
		val := p[eq+1:]
		switch key {
		case "FREQ":
			freq = strings.ToUpper(val)
		case "INTERVAL":
			n, e := strconv.Atoi(val)
			if e != nil {
				return "", 0, 0, nil, fmt.Errorf("invalid INTERVAL %q: %w", val, e)
			}
			interval = n
		case "COUNT":
			n, e := strconv.Atoi(val)
			if e != nil {
				return "", 0, 0, nil, fmt.Errorf("invalid COUNT %q: %w", val, e)
			}
			count = n
		case "UNTIL":
			tm, e := parseUntil(val)
			if e != nil {
				return "", 0, 0, nil, e
			}
			until = &tm
		default:
			// unknown parts are ignored within the supported subset
		}
	}
	if freq == "" {
		return "", 0, 0, nil, errors.New("RRULE missing FREQ")
	}
	switch freq {
	case "DAILY", "WEEKLY", "MONTHLY":
		// supported
	case "YEARLY", "HOURLY", "MINUTELY", "SECONDLY":
		return "", 0, 0, nil, fmt.Errorf("unsupported RRULE FREQ=%s", freq)
	default:
		return "", 0, 0, nil, fmt.Errorf("unsupported RRULE FREQ=%s", freq)
	}
	if interval < 1 {
		return "", 0, 0, nil, fmt.Errorf("INTERVAL must be >= 1, got %d", interval)
	}
	return freq, interval, count, until, nil
}

// parseUntil parses an RRULE UNTIL value (DATE, UTC DATE-TIME, or local
// DATE-TIME).
func parseUntil(v string) (time.Time, error) {
	if strings.HasSuffix(v, "Z") {
		return time.Parse("20060102T150405Z", v)
	}
	if len(v) == 8 {
		return time.Parse("20060102", v)
	}
	return time.Parse("20060102T150405", v)
}

// advance moves occ forward by one recurrence step.
func advance(occ time.Time, freq string, interval int) time.Time {
	switch freq {
	case "DAILY":
		return occ.AddDate(0, 0, interval)
	case "WEEKLY":
		return occ.AddDate(0, 0, 7*interval)
	case "MONTHLY":
		return occ.AddDate(0, interval, 0)
	}
	return occ
}
