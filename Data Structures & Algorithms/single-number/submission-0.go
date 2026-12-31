func singleNumber(nums []int) int {
	ans := 0
	for _, val := range nums{
		ans  = ans ^ val
	}
	return ans
}
