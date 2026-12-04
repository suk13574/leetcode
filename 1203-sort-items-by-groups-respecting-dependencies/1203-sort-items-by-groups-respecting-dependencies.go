func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	groups := make(map[int][]int)

	for i := 0; i < n; i++ {
		if group[i] == -1 {
			group[i] = m
			m++
		}

		g := group[i]
		groups[g] = append(groups[g], i)
	}

	itemGraph := make(map[int][]int)

	for v, item := range beforeItems {
		for _, u := range item {
			itemGraph[u] = append(itemGraph[u], v)
		}
	}

	groupGraph := make(map[int][]int)

	for u, items := range itemGraph {
		for _, v := range items {
			gu, gv := group[u], group[v]
			if gu != gv {
				groupGraph[gu] = append(groupGraph[gu], gv)
			}
		}
	}

	groupOrder := topologicalSort(m, groupGraph)

	if len(groupOrder) != m {
		return []int{}
	}

	itemOrder := topologicalSort(n, itemGraph)

	if len(itemOrder) != n {
		return []int{}
	}

	sortedGroups := make(map[int][]int)

	for _, item := range itemOrder {
		g := group[item]
		sortedGroups[g] = append(sortedGroups[g], item)
	}

	res := []int{}
	for _, g := range groupOrder {
		res = append(res, sortedGroups[g]...)
	}

	return res
}

func topologicalSort(n int, graph map[int][]int) []int {
	indegree := make([]int, n)

	for _, items := range graph {
		for _, v := range items {
			indegree[v]++
		}
	}

	queue := []int{}

	for i := 0; i < n; i++ {
		if indegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	res := []int{}

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]

		res = append(res, u)

		for _, v := range graph[u] {
			indegree[v]--

			if indegree[v] == 0 {
				queue = append(queue, v)
			}
		}
	}

	if len(res) != n {
		return []int{}
	}

	return res
}
