package lexer

import (
	"errors"
	"fmt"
	"strings"
)

// Param is a content-line parameter of the form NAME=VALUE[,VALUE...].
type Param struct {
	Name   string
	Values []string
}

// ContentLine is a single unfolded iCalendar property line.
type ContentLine struct {
	Name   string
	Params []Param
	Value  string
}

// Unfold reverses RFC 5545 line folding. A continuation line begins with a
// single space or tab and is appended (without that leading whitespace) to the
// preceding content line.
func Unfold(data []byte) []string {
	raw := string(data)
	lines := strings.Split(raw, "\n")
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimRight(ln, "\r")
		if len(ln) > 0 && (ln[0] == ' ' || ln[0] == '\t') {
			if len(out) > 0 {
				out[len(out)-1] += ln[1:]
			}
			continue
		}
		out = append(out, ln)
	}
	return out
}

// ParseLine parses a single content line into a ContentLine. The header
// (NAME;params) is split from the value at the first unescaped colon that is
// not enclosed in a double-quoted parameter value.
func ParseLine(line string) (ContentLine, error) {
	if line == "" {
		return ContentLine{}, errors.New("empty content line")
	}
	inQuote := false
	i := 0
	for i < len(line) {
		c := line[i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == '"' {
			inQuote = !inQuote
			i++
			continue
		}
		if c == ':' && !inQuote {
			break
		}
		i++
	}
	if i >= len(line) {
		return ContentLine{}, fmt.Errorf("line has no value separator ':': %q", line)
	}
	header := line[:i]
	value := line[i+1:]
	parts, err := splitHeader(header)
	if err != nil {
		return ContentLine{}, err
	}
	if len(parts) == 0 || parts[0] == "" {
		return ContentLine{}, fmt.Errorf("line has no property name: %q", line)
	}
	cl := ContentLine{Name: parts[0], Value: value}
	for _, p := range parts[1:] {
		param, perr := parseParam(p)
		if perr != nil {
			return ContentLine{}, perr
		}
		cl.Params = append(cl.Params, param)
	}
	return cl, nil
}

// splitHeader splits "NAME;P1;P2" on semicolons that are outside double
// quotes.
func splitHeader(header string) ([]string, error) {
	var parts []string
	var cur strings.Builder
	inQuote := false
	for i := 0; i < len(header); i++ {
		c := header[i]
		switch c {
		case '\\':
			cur.WriteByte(c)
			if i+1 < len(header) {
				cur.WriteByte(header[i+1])
				i++
			}
		case '"':
			inQuote = !inQuote
			cur.WriteByte(c)
		case ';':
			if inQuote {
				cur.WriteByte(c)
			} else {
				parts = append(parts, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteByte(c)
		}
	}
	if inQuote {
		return nil, errors.New("unterminated quote in parameters")
	}
	parts = append(parts, cur.String())
	return parts, nil
}

// parseParam parses a single "NAME=VALUE" parameter. Quoted values keep their
// content verbatim (with escaped quotes unescaped); otherwise a value may be a
// comma-separated list.
func parseParam(p string) (Param, error) {
	eq := strings.IndexByte(p, '=')
	if eq < 0 {
		return Param{}, fmt.Errorf("invalid parameter (no '='): %q", p)
	}
	name := p[:eq]
	val := p[eq+1:]
	if strings.HasPrefix(val, "\"") {
		if !strings.HasSuffix(val, "\"") || len(val) < 2 {
			return Param{}, fmt.Errorf("unterminated quoted parameter value: %q", val)
		}
		inner := strings.ReplaceAll(val[1:len(val)-1], "\\\"", "\"")
		return Param{Name: name, Values: []string{inner}}, nil
	}
	return Param{Name: name, Values: strings.Split(val, ",")}, nil
}

// Tokenize unfolds the input and parses every content line, skipping blank
// lines and comment lines (those beginning with ';'). Malformed lines yield an
// error.
func Tokenize(data []byte) ([]ContentLine, error) {
	lines := Unfold(data)
	out := make([]ContentLine, 0, len(lines))
	for _, ln := range lines {
		if ln == "" {
			continue
		}
		if ln[0] == ';' {
			continue
		}
		cl, err := ParseLine(ln)
		if err != nil {
			return nil, err
		}
		out = append(out, cl)
	}
	return out, nil
}
