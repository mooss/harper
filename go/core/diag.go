package core

// Diag is an error tied to a source location.
type Diag struct {
	Err  error
	Span Span
}

func (d *Diag) Error() string { return d.Span.String() + ": " + d.Err.Error() }
func (d *Diag) Unwrap() error { return d.Err }
