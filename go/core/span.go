package core

import "fmt"

// Span identifies a half-open byte range [Start, End) within a Source.
type Span struct {
	Src   *Source
	Start int
	End   int
}

// Text returns the source text covered by the span.
func (s Span) Text() string {
	if s.Src == nil {
		return ""
	}
	return s.Src.Content[s.Start:s.End]
}

// String returns the file:line:col location of the span start, counting newlines in the source only
// when called.
// Columns count Unicode code points (runes) from the start of the line, not bytes, so a multi-byte
// character advances the column by one.
func (s Span) String() string {
	if s.Src == nil {
		return fmt.Sprintf("byte %d", s.Start)
	}
	line, col := 1, 1
	end := min(s.Start, len(s.Src.Content))
	for _, r := range s.Src.Content[:end] {
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return fmt.Sprintf("%s:%d:%d", s.Src.Filename, line, col)
}
