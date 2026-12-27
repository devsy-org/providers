package options

//go:fix inline
func Ptr[K any](m K) *K {
	return new(m)
}
