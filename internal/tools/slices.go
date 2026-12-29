package tools

// Reverse returns a reversed copy of the slice
func SliceReverse[T any](src []T) []T {
	dst := make([]T, len(src))

	for i, v := range src {
		dst[len(src)-1-i] = v
	}

	return dst
}

// MapKeys returns all keys from the map
func SliceMapKeys[K comparable, V any](src map[K]V) []K {
	dst := make([]K, 0, len(src))

	for k := range src {
		dst = append(dst, k)
	}

	return dst
}

// MapValues returns all values from the map
func SliceMapValues[K comparable, V any](src map[K]V) []V {
	dst := make([]V, 0, len(src))

	for _, v := range src {
		dst = append(dst, v)
	}

	return dst
}

// Prepend returns a slice with elements added at the beginning
func SlicePrepend[T any](src []T, values ...T) []T {
	dst := make([]T, 0, len(src)+len(values))
	dst = append(dst, values...)
	dst = append(dst, src...)

	return dst
}
