package core

import (
	"fmt"
	"os"
	"unsafe"
)

// Source is a named unit of text input.
type Source struct {
	Filename string
	Content  string
}

// NewSource returns a Source holding the given content under the given filename.
func NewSource(filename, content string) *Source {
	return &Source{Filename: filename, Content: content}
}

// OpenSource reads the named file into a Source.
func OpenSource(filename string) (*Source, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return NewSource(filename, string(content)), nil
}

// Span identifies a half-open byte range [Start, End) within a Source.
type Span struct {
	Src   *Source
	Start int
	End   int
}

// Text returns the source text covered by the span.
func (s Span) Text() string {
	if s.Src == nil || s.Start <= s.End {
		return ""
	}

	start := unsafe.Add(unsafe.Pointer(unsafe.StringData(s.Src.Content)), s.Start)
	return unsafe.String((*byte)(start), s.End-s.Start)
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

// Token is a token of type T, its source text and its location within a source.
type Token[T any] struct {
	Type     T
	Location Span
}

func (tok Token[T]) Text() string { return tok.Location.Text() }
