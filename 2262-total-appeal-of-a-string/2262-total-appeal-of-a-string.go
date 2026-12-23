func appealSum(s string) int64 {
	n := len(s)

	last := make([]int, 26)
	for i := 0; i < 26; i++ {
		last[i] = -1
	}

	var cur, res int64

	for i := 0; i < n; i++ {
		ch := s[i]

		prev := last[ch-'a']

		cur += int64(i - prev)

		res += cur

		last[ch-'a'] = i
	}

	return res
}
