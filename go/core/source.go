package core

import "os"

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
