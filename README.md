# ical-parse

Parse iCalendar (RFC 5545) VEVENT components and expand limited RRULE
recurrences into occurrence times. Standard library only.

## Build

    go build ./...

## Test

    go test ./...

## CLI

    ical-parse events example/cal.ics
    ical-parse expand example/cal.ics 2026-01-01 2026-12-31
