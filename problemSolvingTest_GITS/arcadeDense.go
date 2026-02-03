package main
import (
	"fmt"
	"sort"
)

func denseRanking(scores []int, myScores []int) []int {
	uniqueScores := []int{}
	for i := 0; i < len(scores); i++ {
		if i == 0 || scores[i] != scores[i-1] {
			uniqueScores = append(uniqueScores, scores[i])
		}
	}

	result := make([]int, len(myScores))
	n := len(uniqueScores)

	for i, score := range myScores {
		rank := n + 1
		for j := 0; j < n; j++ {
			if score >= uniqueScores[j] {
				rank = j + 1
				break
			}
		}
		result[i] = rank
	}
	fmt.Println("Rank kamu: ")
	return result
}

func finalLeaderBoard(scores []int, myScores []int) []int {
	finalScores := []int{}

	for _, scores := range scores {
		finalScores = append(finalScores, scores)
	}

	for _, scores := range myScores {
		finalScores = append(finalScores, scores)
	}

	sort.Sort(sort.Reverse(sort.IntSlice(finalScores)))
	return finalScores
}

func main() {
	var n, m int
	fmt.Scan(&n)

	scores := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&scores[i])
	}

	fmt.Scan(&m)

	myScores := make([]int, m)
	for i := 0; i < m; i++ {
		fmt.Scan(&myScores[i])
	}

	ranks := denseRanking(scores, myScores)
	for i := 0; i < len(ranks); i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(ranks[i])
	}
	fmt.Println()

	fmt.Println("Final Leaderboard:")
	leaderboard := finalLeaderBoard(scores, myScores)
	for i := 0; i < len(leaderboard); i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(leaderboard[i])
	}	
	fmt.Println()
}