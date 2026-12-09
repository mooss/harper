package core

import (
	"errors"
	"fmt"
)

// Loc identifies a half-open byte range [Start, End) within a Source.
type Loc struct {
	Src   *Source
	Start int
	End   int
}

// FmtErr formats a new *Diag error from a format string and arguments.
func (l Loc) FmtErr(format string, args ...any) error {
	return NewDiag(l, fmt.Errorf(format, args...))
}

// Join merges two locations originating from the same source into the smallest location covering
// both, spanning from the minimum start to the maximum end.
// Will return the non nil source when one source is nil and will return itself when the sources
// differ.
func (l Loc) Join(other Loc) Loc {
	switch {
	case l.Src == nil && other.Src == nil:
		return Loc{Start: min(l.Start, other.Start), End: max(l.End, other.End)}
	case l.Src == nil:
		return other
	case other.Src == nil:
		return l
	case l.Src != other.Src:
		return l
	default:
		return Loc{Src: l.Src, Start: min(l.Start, other.Start), End: max(l.End, other.End)}
	}
}

// NewErr creates a new *Diag error from a message.
func (l Loc) NewErr(msg string) error { return NewDiag(l, errors.New(msg)) }

// Position returns the line:col location of the start.
func (l Loc) Position() string {
	if l.Src == nil {
		return fmt.Sprintf("byte %d", l.Start)
	}
	line, col := 1, 1
	end := min(l.Start, len(l.Src.Content))
	for _, r := range l.Src.Content[:end] {
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return fmt.Sprintf("%d:%d", line, col)
}

// String returns the file:line:col location of the start.
// Columns count Unicode code points (runes) from the start of the line, not bytes, so a multi-byte
// character advances the column by one.
func (l Loc) String() string {
	if l.Src == nil {
		return fmt.Sprintf("byte %d", l.Start)
	}
	return l.Src.Filename + ":" + l.Position()
}

// Text returns the source text covered by the span.
func (l Loc) Text() string {
	if l.Src == nil {
		return ""
	}
	return l.Src.Content[l.Start:l.End]
}

// Wrap ensures a non-nil err is wrapped in a *Diag.
// If the error's unwrap chain already contains a *Diag, err is returned unchanged, keeping the
// first or outermost *Diag and its Loc.
func (l Loc) Wrap(err error) error {
	if err == nil {
		return nil
	}
	if _, hasDiag := errors.AsType[*Diag](err); hasDiag {
		return err
	}
	return NewDiag(l, err)
}

// Wrap2 wraps a result-error pair, ensuring a non-nil err is wrapped in a *Diag.
func (l Loc) Wrap2[R any](res R, err error) (R, error) { return res, l.Wrap(err) }

///////////////////////
// LocLike and NoLoc //

// LocLike is the high-level part of core.Loc's interface that creates errors.
type LocLike interface {
	FmtErr(string, ...any) error
	NewErr(string) error
	Wrap(error) error
}

// NoLoc is a fake core.Loc implementation that returns plain errors.
type NoLoc struct{}

// FmtErr formats a new plain error from a format string and arguments.
func (NoLoc) FmtErr(format string, args ...any) error { return fmt.Errorf(format, args...) }

// NewErr creates a new plain error from a message.
func (NoLoc) NewErr(msg string) error { return errors.New(msg) }

// Wrap returns err unchanged.
func (NoLoc) Wrap(err error) error { return err }

// Wrap2 returns a helper that wraps a result-error pair using wrapper.
func Wrap2[R any, W interface{ Wrap(error) error }](wrapper W) func(res R, err error) (R, error) {
	return func(res R, err error) (R, error) { return res, wrapper.Wrap(err) }
}
