package util

import "strconv"

// FormatNumber writes the number with commas, like 10,000.
func FormatNumber(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
