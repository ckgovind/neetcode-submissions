func twoSum(nums []int, target int) []int {
    hashMap := make(map[int]int)
	ans := make([]int,0,2)
	for i, val := range nums{
		if indx, ok := hashMap[target - val];ok{
			ans = append(ans,indx,i)
			return ans
		}
		hashMap[val] = i
	}
	return ans
}
