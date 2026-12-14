func minEatingSpeed(piles []int, h int) int {
	l, r := 1, 0 // left & right range of k
	for _, p := range piles {
		if p > r {
			r = p
		}
	}

	res := r
	for l <= r {
		k := (l+r)/2
		time := 0
		for _, p := range piles {
			time += int(math.Ceil(float64(p) / float64(k)))
		}
		if time <= h {
			res = k
			r = k - 1
		} else {
			l = k + 1
		}
	}
	return res
}
