package mnemonic

// ResolveWordCandidates returns all dictionary matches within maxDist, sorted by distance.
func (d *Dictionary) ResolveWordCandidates(token string, maxDist int) []wordCandidate {
	norm := normalizeForLanguage(d.Language, token)
	if norm == "" {
		return nil
	}
	if idx, found := d.Exact[norm]; found {
		return []wordCandidate{{Index: idx, Word: d.Words[idx], Distance: 0}}
	}
	if !d.Fuzzy || maxDist <= 0 {
		return nil
	}

	tokenLen := len([]rune(norm))
	limit := MaxDistanceForWord(tokenLen, maxDist)
	var candidates []wordCandidate

	for delta := -limit; delta <= limit; delta++ {
		for _, cand := range d.ByLength[tokenLen+delta] {
			dist := LevenshteinDistance(norm, cand.Word, limit)
			if dist <= limit {
				candidates = append(candidates, wordCandidate{
					Index:    cand.Index,
					Word:     d.Words[cand.Index],
					Distance: dist,
				})
			}
		}
	}

	if len(candidates) == 0 {
		return nil
	}

	// Sort by distance ascending (simple insertion sort for small slices)
	for i := 1; i < len(candidates); i++ {
		j := i
		for j > 0 && candidates[j].Distance < candidates[j-1].Distance {
			candidates[j], candidates[j-1] = candidates[j-1], candidates[j]
			j--
		}
	}
	return candidates
}

type wordCandidate struct {
	Index    int
	Word     string
	Distance int
}
