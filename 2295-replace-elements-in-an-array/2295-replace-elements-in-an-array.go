func arrayChange(nums []int, operations [][]int) []int {
	numsMap := make(map[int]int)

	for i, num := range nums {
		numsMap[num] = i
	}

	for _, op := range operations {
		old, new := op[0], op[1]

		numsMap[new] = numsMap[old]
		delete(numsMap, old)
	}

	res := make([]int, len(nums))
	for k, v := range numsMap {
		res[v] = k
	}

	return res
}