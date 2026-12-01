func maxLength(nums []int) int {
    n := len(nums)
    res := 0

    for l := 0; l < n; l++ {
        prod := int64(nums[l])
        gcd := nums[l]
        lcm := nums[l]

        for r := l + 1; r < n; r++ {
            prod *= int64(nums[r])
            gcd = getGCD(gcd, nums[r])
            lcm = getLCM(lcm, nums[r])

            if prod > int64(gcd) * int64(lcm) {
                break
            } else if prod == int64(gcd) * int64(lcm) {
                res = max(res, r-l+1)
            }
        }
    }

    return res
}

func getGCD(a, b int) int {
    for b != 0 {
        a, b = b, a%b
    }
    return a
}

func getLCM(a, b int) int {
    return (a / getGCD(a, b)) * b
}