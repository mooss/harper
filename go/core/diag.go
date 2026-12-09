package core

// Diag is an error tied to a source location.
type Diag struct {
	Err error
	Loc Loc
}

// NewDiag returns a *Diag tying err to loc.
func NewDiag(loc Loc, err error) *Diag { return &Diag{Err: err, Loc: loc} }

// Error returns the location-prefixed error message.
func (d *Diag) Error() string { return d.Loc.String() + ": " + d.Err.Error() }

// Unwrap returns the underlying error.
func (d *Diag) Unwrap() error { return d.Err }
