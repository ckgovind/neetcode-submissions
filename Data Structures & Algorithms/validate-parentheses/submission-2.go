func isValid(s string) bool {
    r := []rune(s)
	st := make([]rune, 0)

	for _, b := range r{
		switch b{
			case '(','{','[':
				st = append(st, b)
			case ')':
				if len(st) == 0 || st[len(st)-1] != '('{
					return false
				}else{
					st = st[:len(st)-1]
				}
			case '}':
				if len(st) == 0 || st[len(st)-1] != '{'{
					return false
				}else{
					st = st[:len(st)-1]
				}
			case ']':
				if len(st) == 0 || st[len(st)-1] != '['{
					return false
				}else{
					st = st[:len(st)-1]
				}
		}
	}

	if len(st) > 0{
		return false
	}

	return true
}