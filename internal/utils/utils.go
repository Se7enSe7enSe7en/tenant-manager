package utils

// Dereferences a pointer safely, returns the zero value of the type if nil pointer
//   - This function is meant to prevent nil pointer dereference panic
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}
