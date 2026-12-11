package typ

// Truthy returns the truthyness of a value, the only false-ish value is the boolean false,
// everything else is true-ish.
func Truthy(value any) bool {
	switch val := value.(type) {
	case Bool:
		return bool(val)
	default:
		return true
	}
}
