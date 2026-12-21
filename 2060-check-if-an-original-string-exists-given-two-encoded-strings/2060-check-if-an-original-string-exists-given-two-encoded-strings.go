type key struct {
	i, j, diff int
}

func isLetter(ch byte) bool {
	return ch >= 'a' && ch <= 'z'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func possiblyEquals(s1 string, s2 string) bool {
	n1, n2 := len(s1), len(s2)
	dp := make(map[key]bool)

	var dfs func(i, j, diff int) bool
	dfs = func(i, j, diff int) bool {
		if i == n1 && j == n2 {
			return diff == 0
		}

		k := key{i, j, diff}

		if result, ok := dp[k]; ok {
			return result
		}

		num1 := 0
		for p1 := i; p1 < n1 && isDigit(s1[p1]); p1++ {
			num1 *= 10
			num1 += int(s1[p1] - '0')

			if dfs(p1+1, j, diff+num1) {
				dp[k] = true
				return true
			}
		}

		num2 := 0
		for p2 := j; p2 < n2 && isDigit(s2[p2]); p2++ {
			num2 *= 10
			num2 += int(s2[p2] - '0')

			if dfs(i, p2+1, diff-num2) {
				dp[k] = true
				return true
			}
		}

		if diff > 0 && j < n2 && isLetter(s2[j]) {
			if dfs(i, j+1, diff-1) {
				dp[k] = true
				return true
			}
		}

		if diff < 0 && i < n1 && isLetter(s1[i]) {
			if dfs(i+1, j, diff+1) {
				dp[k] = true
				return true
			}
		}

		if diff == 0 && i < n1 && j < n2 && s1[i] == s2[j] && isLetter(s1[i]) {
			if dfs(i+1, j+1, diff) {
				dp[k] = true
				return true
			}

		}

		dp[k] = false
		return false
	}

	return dfs(0, 0, 0)
}