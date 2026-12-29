func isPalindrome(str string) bool {
	

	s := []rune(str)
	var i, j int = 0, len(s) - 1


	for j >= i {
		fmt.Println(s[i],s[j])
		if notAlphanum(s[i]){
			i++
			continue
		}
		
		if notAlphanum(s[j]){
			j--
			continue
		}

		if !compareAlphanum(s[j],s[i]){
			return false
		}

		j--
		i++
	}

	return true
}


func notAlphanum(s rune) bool{
	if s >= 'A' && s <= 'Z' ||
	   s >= 'a' && s <= 'z' ||
	   s >= '0' && s <= '9'{
		return false
	} 

	return true
}

func lowercase(s rune) rune{
	if int(s) >= int('A') && int(s) <=int('Z'){
		return s - 'A' + 'a' 
	}
	return s
}

func compareAlphanum(s rune, p rune) bool{
	return lowercase(s) == lowercase(p)
}


