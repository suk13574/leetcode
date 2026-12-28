func flipLights(n int, presses int) int {
	n = min(n, 6)

	bulbs := (1 << n) - 1

	pressButton := func(i, bit int) int {

		switch i {
		case 0:
			bit ^= bulbs
		case 1:
			for j := 0; j < n; j++ {
				if (j+1)%2 == 0 {
					bit ^= 1 << j
				}
			}
		case 2:
			for j := 0; j < n; j++ {
				if (j+1)%2 == 1 {
					bit ^= 1 << j
				}
			}
		case 3:
			for j := 0; j < n; j += 3 {
				bit ^= 1 << j
			}
		}

		return bit
	}

	res := make(map[int]bool)

	for mask := 0; mask < 1<<4; mask++ {
		bit := bulbs
		cnt := 0

		for i := 0; i < 4; i++ {
			if mask&(1<<i) != 0 {
				cnt++
				bit = pressButton(i, bit)
			}
		}

		if cnt <= presses && (presses-cnt)%2 == 0 {
			res[bit] = true
		}
	}

	return len(res)
}