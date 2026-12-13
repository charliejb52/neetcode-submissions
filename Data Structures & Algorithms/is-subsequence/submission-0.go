func isSubsequence(s string, t string) bool {
	// keep pointer i to which char of s we're looking for
	// loop through t and when the current char == s[i]:
	// i++, if i == len(s) return true
	i := 0
	n := len(s); if n == 0 { return true }
	curr_s := s[0:1]

	for _, char := range(t) {
		if string(char) == curr_s {
			i++; if i == n { return true }
			curr_s = s[i:i+1]
		}
	}

	return false

}
