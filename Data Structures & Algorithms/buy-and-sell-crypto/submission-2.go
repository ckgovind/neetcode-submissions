func maxProfit(prices []int) int {
	st := make([]int,0)
	mx := 0
	st = append(st, prices[0])
	for _, p := range prices[1:]{
		for len(st) > 0 && st[len(st)-1] > p {
			mx = maxOf(mx,st[len(st)-1] - st[0])
			st = st[:len(st)-1]
		}
		st = append(st,p)		 
	}
	for len(st) > 0{
			mx = maxOf(mx,st[len(st)-1] - st[0])
			st = st[:len(st)-1]
		}

	return mx

}

func maxOf(a, b int)int{
	if a > b {
		return a
	}
	return b
}
