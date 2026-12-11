func insert(intervals [][]int, newInterval []int) [][]int {
	i, n := 0, len(intervals)
    res := make([][]int, 0, n + 1)

	// 1. add items before start of new interval to result
	for i < n && intervals[i][1] < newInterval[0] {
		res = append(res, intervals[i])
		i++
	}

	// 2. merge all overlapping intervals into the newInterval
	for i < n && intervals[i][0] <= newInterval[1] {
		newInterval[0] = min(newInterval[0], intervals[i][0])
		newInterval[1] = max(newInterval[1], intervals[i][1])
		i++
	}
	res = append(res, newInterval)

	// 3. add remaning items to res
	for i < n {
		res = append(res, intervals[i])
		i++
	}
	return res
}
