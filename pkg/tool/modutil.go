package tool

// isVersionElement reports whether s is "v" followed by a normalized decimal integer greater than 1.
func isVersionElement(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	if s[1] == '0' || s == "v1" {
		return false
	}
	return true
}
