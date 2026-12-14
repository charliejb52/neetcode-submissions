func sumCounts(nums []int) int {
	tot := 0
	n := len(nums)

	// loop through all possible lengths of subarrays of nums
	for l := 1; l <= n; l++ {
		// explore each possible subarray on length l
		for start := 0; start <= (n - l); start++ {
			dist := 0
			seen := make(map[int]bool)

			// loop through numbers in the subarray keeping track of
			// what has been seen using a set
			for i := start; i < (start + l); i++ {
				// if we haven't seen in the subarray, add 1 to dist and
				// add the value to seen
				if seen[nums[i]] == false {
					dist++
					seen[nums[i]] = true
				}
			}

			tot += (dist*dist)
		}
	}

	return tot

}
