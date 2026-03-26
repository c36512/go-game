package utils

func Contains[T comparable](slice []T, v T) bool {
	for _, item := range slice {
		if item == v {
			return true
		}
	}
	return false
}

func RemoveAt[T any](s []T, idx int) []T {
	if idx < 0 || idx >= len(s) {
		return s
	}
	return append(s[:idx], s[idx+1:]...)
}
