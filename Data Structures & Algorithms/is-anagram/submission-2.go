func isAnagram(s string, t string) bool {
	var alphaMap [26]int
	for _, st := range s{
		alphaMap[st - 'a']+=1 
	}

	for _ ,tt := range t{
		alphaMap[tt - 'a'] -=1
	}

	for _, val := range alphaMap{
		if val != 0{
			return false
		}
	}
	return true
}
