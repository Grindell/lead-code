package palondrome

func IsIntPalindrome(x int) bool {
	if x < 0 {
		return false
	}

	orig, rev := x, 0
	for x != 0 {
		d := x % 10
		rev = rev*10 + d
		x /= 10
	}

	return orig == rev
}
