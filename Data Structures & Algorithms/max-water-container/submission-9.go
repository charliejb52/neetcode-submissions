func maxArea(heights []int) int {
	max_water := 0
	left, right := 0, len(heights)-1

	while := true
	for while {
		// stop iterating once left and right pointers converge
		if left == right {
			while = false
		}

		left_h, right_h := heights[left], heights[right]
		this_water := min(left_h, right_h) * (right-left)
		if this_water > max_water {
			max_water = this_water
		}

		if left_h > right_h {
			right--
		} else {
			left++
		}

	}

	return max_water
}
