func insert(intervals [][]int, newInterval []int) [][]int {
	res := make([][]int, 0, len(intervals) + 1)
	i, n := 0, len(intervals)

	// 1. add all items before new interval starts
	for i < n && intervals[i][1] < newInterval[0] {
		res = append(res, intervals[i])
		i++
	}

	// 2. merge overlapping items into the new interval
	for i < n && intervals[i][0] <= newInterval[1] {
		newInterval[0] = min(newInterval[0], intervals[i][0])
		newInterval[1] = max(newInterval[1], intervals[i][1])
		i++
	}
	res = append(res, newInterval)

	// 3. add remaining items to result
	for i < n {
		res = append(res, intervals[i])
		i++
	}

	return res
}
