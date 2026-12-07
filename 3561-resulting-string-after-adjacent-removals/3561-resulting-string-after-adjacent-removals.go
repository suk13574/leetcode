func resultingString(s string) string {
	stack := []byte{}

	for _, ch := range s {
		stack = append(stack, byte(ch))

        n := len(stack)

	    if n >= 2 {
			s1, s2 := stack[n-1], stack[n-2]
			gap := abs(int(s1) - int(s2))

			if gap == 1 || gap == 25 {
				stack = stack[:n-2]
			}
		}
	}

	return string(stack)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}