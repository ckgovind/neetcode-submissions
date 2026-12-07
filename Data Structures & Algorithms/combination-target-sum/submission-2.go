func combinationSum(nums []int, target int) [][]int {
	res := make([][]int, 0)
	curr := make([]int, 0)
	currSum := 0

	var dfs func(int)
	dfs = func(indx int) {
		if currSum > target || indx >= len(nums) {
			return
		}

		if currSum == target {
			combination := make([]int, len(curr))
			copy(combination, curr)
			res = append(res, combination)
			return
		}

		num := nums[indx]

		// Take this number. Stay at the same index so it can be used again.
		curr = append(curr, num)
		currSum += num
		dfs(indx)

		// Restore the partial combination before moving to the next number.
		curr = curr[:len(curr)-1]
		currSum -= num
		dfs(indx + 1)
	}

	dfs(0)
	return res
}