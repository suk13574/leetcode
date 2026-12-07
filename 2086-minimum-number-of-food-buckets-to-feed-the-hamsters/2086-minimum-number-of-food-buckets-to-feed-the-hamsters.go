func minimumBuckets(hamsters string) int {
    n := len(hamsters)

    food := make([]bool, n)
    res := 0

    for i, s := range hamsters {
        if s == '.' {
            continue
        }

        if i-1 >= 0 && food[i-1] {
            continue
        }

        if i+1 < n && hamsters[i+1] == '.' {
            food[i+1] = true
            res++
            continue
        }

        if i-1 >= 0 && hamsters[i-1] == '.' {
            food[i-1] = true
            res++
            continue
        }

        return -1
    }

    return res
}