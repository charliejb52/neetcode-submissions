func replaceElements(arr []int) []int {
	// iterate backwards through the array:
	// keep a running max, at each index replace with the max
	// then replace the max if the old element was greater than it

	max := -1
	var old int

	for i:= (len(arr)-1); i >= 0; i-- {
		old = arr[i]
		arr[i] = max

		if old > max { max = old }
	}

	return arr

}
