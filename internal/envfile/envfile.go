// Package envfile reads and writes .env files.
package envfile

import (
	"regexp"
	"strings"
)

// Problem tells why a line was not kept.
type Problem string

// Reasons to skip a line.
const (
	Unreadable Problem = "unreadable"
	Duplicate  Problem = "duplicate" // a later line sets the same name
)

// Entry is one assignment, or one line that is not.
type Entry struct {
	Line    int
	Name    string
	Value   string
	Problem Problem
	// Reference is set when the value holds ${NAME}: it is kept as written, not replaced.
	Reference bool
}

var (
	assignment = regexp.MustCompile(`^(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)$`)
	reference  = regexp.MustCompile(`\$\{[A-Za-z_][^}]*\}`)
	comment    = regexp.MustCompile(`^#|\s+#.*$`)
	tail       = regexp.MustCompile(`^\s*(#.*)?$`)
)

// Parse reads a .env text. As every common reader does, the last assignment of a name wins.
func Parse(text string) []Entry {
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	var out []Entry
	last := map[string]int{}
	for i := 0; i < len(lines); i++ {
		line, number := strings.TrimSpace(lines[i]), i+1
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := assignment.FindStringSubmatch(line)
		if m == nil {
			out = append(out, Entry{Line: number, Problem: Unreadable})
			continue
		}
		e := Entry{Line: number, Name: m[1]}
		raw := m[2]
		if raw != "" && strings.ContainsRune("'\"`", rune(raw[0])) {
			value, next, ok := quoted(lines, i, raw)
			if !ok {
				out = append(out, Entry{Line: number, Name: e.Name, Problem: Unreadable})
				continue
			}
			e.Value, i = value, next
			e.Reference = raw[0] == '"' && reference.MatchString(value)
		} else {
			if loc := comment.FindStringIndex(raw); loc != nil {
				raw = raw[:loc[0]]
			}
			e.Value = strings.TrimSpace(raw)
			e.Reference = reference.MatchString(e.Value)
		}
		if strings.ContainsRune(e.Value, 0) {
			out = append(out, Entry{Line: number, Name: e.Name, Problem: Unreadable})
			continue
		}
		if prev, ok := last[e.Name]; ok {
			out[prev] = Entry{Line: out[prev].Line, Name: e.Name, Problem: Duplicate}
		}
		last[e.Name] = len(out)
		out = append(out, e)
	}
	return out
}

// quoted reads a quoted value that may span several lines, and returns its last line.
func quoted(lines []string, start int, raw string) (value string, end int, ok bool) {
	quote := raw[0]
	var b strings.Builder
	rest := raw[1:]
	for i := start; ; {
		for j := 0; j < len(rest); j++ {
			c := rest[j]
			if quote == '"' && c == '\\' && j+1 < len(rest) {
				j++
				switch rest[j] {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '"', '\\', '$':
					b.WriteByte(rest[j])
				default:
					b.WriteByte('\\')
					b.WriteByte(rest[j])
				}
				continue
			}
			if c == quote {
				return b.String(), i, tail.MatchString(rest[j+1:])
			}
			b.WriteByte(c)
		}
		if i++; i >= len(lines) {
			return "", start, false
		}
		b.WriteByte('\n')
		rest = lines[i]
	}
}

var plain = regexp.MustCompile(`^[A-Za-z0-9_./:@%+,=-]*$`)

// Pair is a name and its value.
type Pair struct{ Name, Value string }

// Format writes pairs so that Parse, Docker Compose and the usual libraries read them back.
func Format(pairs []Pair) string {
	var b strings.Builder
	for _, p := range pairs {
		b.WriteString(p.Name)
		b.WriteByte('=')
		switch {
		case plain.MatchString(p.Value):
			b.WriteString(p.Value)
		case !strings.ContainsAny(p.Value, "'\n\r"):
			b.WriteString("'" + p.Value + "'")
		default:
			b.WriteString(`"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "\n", `\n`, "\r", `\r`).Replace(p.Value) + `"`)
		}
		b.WriteByte('\n')
	}
	return b.String()
}
