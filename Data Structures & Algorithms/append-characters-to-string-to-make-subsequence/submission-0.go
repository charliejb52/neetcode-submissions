func appendCharacters(s string, t string) int {
	// keep pointer to index and value of current char of t
	t_ind := 0
	t_val := t[0]
	n := len(t)

	// loop once through s, when the current s_val = t_val, iterate t_ind
	// and set t_val = t[t_ind]
	for _, s_val := range s {
		if string(s_val) == string(t_val) {
			t_ind++
			if t_ind == n { return 0 }
			t_val = t[t_ind]
		}
	}

	return (n - t_ind)
    
}