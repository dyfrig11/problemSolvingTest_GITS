package main

import (
	"fmt"
)

func makePalindrome(s []byte, left, right int, k *int) bool{
	if left >= right {
		return true
	}

	if s[left] != s[right] {
		if *k <= 0 {
			return false
		}

		if s[left] > s[right] {
			s[right] = s[left]
		} else {
			s[left] = s[right]
		}
		*k--
	}

	return makePalindrome(s, left+1, right-1, k)
}

func maximizePalindrome(s []byte, left, right int, k *int) {
	if left > right || *k <= 0 {
		return
	}

	if left == right {
		if s[left] != '9' && *k > 0 {
			s[left] = '9'
			*k--
		}
		return
	}

	if s[left] != '9' {
		if *k >= 2 {
			s[left] = '9'
			s[right] = '9'
			*k -= 2
		}
	}

	maximizePalindrome(s, left+1, right-1, k)
}

func highestPalindrome(s string, k int) string {
	sBytes := []byte(s)
	remaining := k

	if !makePalindrome(sBytes, 0, len(sBytes)-1, &remaining) {
		return "-1"
	}

	maximizePalindrome(sBytes, 0, len(sBytes)-1, &remaining)
	return string(sBytes)
}

func main() {
	var s string
	var k int

	fmt.Print("string: ")
	fmt.Scan(&s)
	fmt.Print("k: ")
	fmt.Scan(&k)

	result := highestPalindrome(s, k)
	fmt.Println(result)
}