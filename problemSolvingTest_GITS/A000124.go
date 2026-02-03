package main
import (
	"fmt"
)

func A000124(n int) []int {
	result := make([]int, n)
	result[0] = 1
	for i := 1; i < n; i++ {
		result[i] = result[i-1] + i
	}
	return result
}

func main() {
	var n int
	fmt.Scan(&n)
	sequence := A000124(n)
	for i := 0; i < len(sequence); i++ {
		if i > 0 {
			fmt.Print(" - ")
		}
		fmt.Print(sequence[i])
	}
	fmt.Println()
}