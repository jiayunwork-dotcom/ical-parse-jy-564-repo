package lexer

import (
	"reflect"
	"testing"
)

func TestUnfold(t *testing.T) {
	input := "BEGIN:VEVENT\r\nDESCRIPTION:line one\r\n line two\r\nEND:VEVENT\r\n"
	lines := Unfold([]byte(input))
	want := []string{
		"BEGIN:VEVENT",
		"DESCRIPTION:line oneline two",
		"END:VEVENT",
		"",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("Unfold = %#v, want %#v", lines, want)
	}
}

func TestParseLine(t *testing.T) {
	cl, err := ParseLine("DTSTART;TZID=America/New_York:20260101T090000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cl.Name != "DTSTART" {
		t.Fatalf("name = %q, want DTSTART", cl.Name)
	}
	if len(cl.Params) != 1 || cl.Params[0].Name != "TZID" || cl.Params[0].Values[0] != "America/New_York" {
		t.Fatalf("params = %#v", cl.Params)
	}
	if cl.Value != "20260101T090000" {
		t.Fatalf("value = %q", cl.Value)
	}
}

func TestParseLineQuotedParam(t *testing.T) {
	cl, err := ParseLine("X;FMTTYPE=\"text/plain; charset=utf-8\":hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cl.Params) != 1 {
		t.Fatalf("expected 1 param, got %d", len(cl.Params))
	}
	if cl.Params[0].Values[0] != "text/plain; charset=utf-8" {
		t.Fatalf("quoted value = %q", cl.Params[0].Values[0])
	}
}

func TestParseLineMalformed(t *testing.T) {
	cases := []string{
		"",
		"DTSTART;TZID=America/New_York",
		";:",
	}
	for _, c := range cases {
		if _, err := ParseLine(c); err == nil {
			t.Fatalf("ParseLine(%q) expected error, got nil", c)
		}
	}
}

func TestTokenize(t *testing.T) {
	data := []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\n;a comment\r\nBEGIN:VEVENT\r\nUID:a\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n")
	toks, err := Tokenize(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(toks) != 6 {
		t.Fatalf("expected 6 tokens, got %d (%#v)", len(toks), toks)
	}
}
