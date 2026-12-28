func replaceDigits(s string) string {
	n := len(s)

	res := make([]byte, n)
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			res[i] = s[i]
			continue
		}

		res[i] = s[i-1] + byte(s[i]-'0')
	}

	return string(res)
}