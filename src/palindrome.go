package main

func palindrome(str string) bool {
	rev := ""
	for i := len(str) - 1; i >= 0; i-- {
		rev += string(str[i])
	}

	return rev == str
}
