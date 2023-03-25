package query

import "strings"

// LevenshteinDistance computes the edit distance between two strings.
// The edit distance is the minimum number of single-character edits
// (insertions, deletions, or substitutions) required to change one
// string into the other.
func LevenshteinDistance(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la := len(ra)
	lb := len(rb)

	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	// Use two-row approach to save memory
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)

	for j := 0; j <= lb; j++ {
		prev[j] = j
	}

	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			ins := curr[j-1] + 1
			del := prev[j] + 1
			sub := prev[j-1] + cost

			min := ins
			if del < min {
				min = del
			}
			if sub < min {
				min = sub
			}
			curr[j] = min
		}
		prev, curr = curr, prev
	}

	return prev[lb]
}

// DamerauLevenshteinDistance computes the edit distance allowing
// transposition of two adjacent characters as a single edit operation,
// in addition to insertions, deletions, and substitutions.
func DamerauLevenshteinDistance(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la := len(ra)
	lb := len(rb)

	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	// Full matrix for Damerau-Levenshtein (needs i-2 row)
	d := make([][]int, la+1)
	for i := range d {
		d[i] = make([]int, lb+1)
	}

	for i := 0; i <= la; i++ {
		d[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		d[0][j] = j
	}

	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}

			d[i][j] = minOf(
				d[i-1][j]+1,      // deletion
				d[i][j-1]+1,      // insertion
				d[i-1][j-1]+cost, // substitution
			)

			// transposition
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				trans := d[i-2][j-2] + cost
				if trans < d[i][j] {
					d[i][j] = trans
				}
			}
		}
	}

	return d[la][lb]
}

func minOf(vals ...int) int {
	m := vals[0]
	for _, v := range vals[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

// FuzzyMatch checks if a term matches the query term within the given
// edit distance, respecting the prefix length constraint.
func FuzzyMatch(queryTerm, candidate string, maxEdits, prefixLength int) bool {
	// Check prefix constraint
	if prefixLength > 0 {
		qLower := strings.ToLower(queryTerm)
		cLower := strings.ToLower(candidate)
		if len(qLower) < prefixLength || len(cLower) < prefixLength {
			return false
		}
		if qLower[:prefixLength] != cLower[:prefixLength] {
			return false
		}
	}

	return LevenshteinDistance(queryTerm, candidate) <= maxEdits
}

// FuzzyTerms returns all terms from the candidates that are within
// maxEdits edit distance of the query term.
func FuzzyTerms(queryTerm string, candidates []string, maxEdits, prefixLength int) []string {
	var matches []string
	for _, c := range candidates {
		if FuzzyMatch(queryTerm, c, maxEdits, prefixLength) {
			matches = append(matches, c)
		}
	}
	return matches
}
