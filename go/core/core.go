package core

import (
	"fmt"
	"os"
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
	if s.Src == nil {
		return ""
	}
	return s.Src.Content[s.Start:s.End]
}

// String returns the file:line:col location of the span start, counting newlines in the source
// only when called.
func (s Span) String() string {
	if s.Src == nil {
		return fmt.Sprintf("byte %d", s.Start)
	}
	line, col := 1, 1
	for i := 0; i < s.Start && i < len(s.Src.Content); i++ {
		if s.Src.Content[i] == '\n' {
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
	Value    string
	Location Span
}
