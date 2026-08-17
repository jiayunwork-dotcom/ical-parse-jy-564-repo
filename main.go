package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"ical-parse/internal/model"
	"ical-parse/internal/recur"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ical-parse <command> [arguments]")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  events <file.ics>                    list parsed VEVENTs")
	fmt.Fprintln(os.Stderr, "  expand <file.ics> <from> <to>        expand recurrences in window")
	fmt.Fprintln(os.Stderr, "example:")
	fmt.Fprintln(os.Stderr, "  ical-parse events example/cal.ics")
	fmt.Fprintln(os.Stderr, "  ical-parse expand example/cal.ics 2026-01-01 2026-12-31")
}

func main() {
	fs := flag.NewFlagSet("ical-parse", flag.ContinueOnError)
	fs.Usage = usage
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	args := fs.Args()
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	switch args[0] {
	case "events":
		os.Exit(cmdEvents(args[1:]))
	case "expand":
		os.Exit(cmdExpand(args[1:]))
	default:
		usage()
		os.Exit(2)
	}
}

func readFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return os.ReadFile(path)
}

func cmdEvents(args []string) int {
	efs := flag.NewFlagSet("events", flag.ContinueOnError)
	efs.Usage = usage
	if err := efs.Parse(args); err != nil {
		return 2
	}
	rest := efs.Args()
	if len(rest) != 1 {
		fmt.Fprintln(os.Stderr, "events: expected exactly one .ics file")
		return 2
	}
	data, err := readFile(rest[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "events: %v\n", err)
		return 1
	}
	events, err := model.ParseEvents(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "events: %v\n", err)
		return 1
	}
	for _, ev := range events {
		end := ev.DTEnd.Time.Format(time.RFC3339)
		if ev.HasDuration {
			end = "DURATION=" + ev.Duration.String()
		}
		fmt.Printf("UID=%s SUMMARY=%q DTSTART=%s DTEND=%s RRULE=%q\n",
			ev.UID, ev.Summary, ev.DTStart.Time.Format(time.RFC3339), end, ev.RRULE)
	}
	return 0
}

func cmdExpand(args []string) int {
	xfs := flag.NewFlagSet("expand", flag.ContinueOnError)
	xfs.Usage = usage
	if err := xfs.Parse(args); err != nil {
		return 2
	}
	rest := xfs.Args()
	if len(rest) != 3 {
		fmt.Fprintln(os.Stderr, "expand: expected <file.ics> <from> <to>")
		return 2
	}
	data, err := readFile(rest[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "expand: %v\n", err)
		return 1
	}
	from, err := time.Parse("2006-01-02", rest[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "expand: invalid from date %q: %v\n", rest[1], err)
		return 1
	}
	to, err := time.Parse("2006-01-02", rest[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "expand: invalid to date %q: %v\n", rest[2], err)
		return 1
	}
	to = to.AddDate(0, 0, 1)

	events, err := model.ParseEvents(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "expand: %v\n", err)
		return 1
	}
	for _, ev := range events {
		occs, err := recur.Expand(ev, from, to)
		if err != nil {
			fmt.Fprintf(os.Stderr, "expand: %v\n", err)
			return 1
		}
		for _, o := range occs {
			fmt.Println(o.Format(time.RFC3339))
		}
	}
	return 0
}
