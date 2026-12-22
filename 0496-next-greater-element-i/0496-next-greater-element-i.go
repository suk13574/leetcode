func nextGreaterElement(nums1 []int, nums2 []int) []int {
    nextGreater := make(map[int]int)
    stack := []int{}
    
    for _, v := range nums2 {
        for len(stack) > 0 && v > stack[len(stack)-1] {
            top := stack[len(stack)-1]
            nextGreater[top] = v
            stack = stack[:len(stack)-1]
        }

        stack = append(stack, v)
    }

    for _, top := range stack {
        nextGreater[top] = -1
    }

    res := make([]int, len(nums1))
    for i, v := range nums1 {
        res[i] = nextGreater[v]
    }

    return res
}