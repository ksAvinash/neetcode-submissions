func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	active := 0
	res := [][]int{intervals[0]}

	for _, item := range intervals[1:] {
		if item[0] <= res[active][1] {
			res[active][1] = max(res[active][1], item[1])
		} else {
			res = append(res, item)
			active++
		}
	}
	return res
}
