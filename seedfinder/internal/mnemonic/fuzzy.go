package mnemonic

import "unicode/utf8"

// MaxDistanceForWord returns allowed edit distance based on word length.
func MaxDistanceForWord(length int, globalMax int) int {
	if length <= 3 {
		return min(1, globalMax)
	}
	if length <= 6 {
		return min(2, globalMax)
	}
	return globalMax
}

// LevenshteinDistance computes edit distance with early exit.
func LevenshteinDistance(a, b string, maxDist int) int {
	if a == b {
		return 0
	}
	la, lb := len(a), len(b)
	if abs(la-lb) > maxDist {
		return maxDist + 1
	}
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	if la > lb {
		a, b = b, a
		la, lb = lb, la
	}

	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}

	for i := 1; i <= la; i++ {
		curr[0] = i
		rowMin := curr[0]
		ra, _ := utf8.DecodeRuneInString(a[i-1:])
		for j := 1; j <= lb; j++ {
			cost := 1
			rb, _ := utf8.DecodeRuneInString(b[j-1:])
			if ra == rb {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			curr[j] = min(del, min(ins, sub))
			if curr[j] < rowMin {
				rowMin = curr[j]
			}
		}
		if rowMin > maxDist {
			return maxDist + 1
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
