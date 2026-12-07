package core

// Diag is an error tied to a source location.
type Diag struct {
	Err error
	Loc Loc
}

func NewDiag(loc Loc, err error) *Diag { return &Diag{Err: err, Loc: loc} }

func (d *Diag) Error() string { return d.Loc.String() + ": " + d.Err.Error() }
func (d *Diag) Unwrap() error { return d.Err }
