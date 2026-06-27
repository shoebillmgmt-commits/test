package mnemonic

import (
	"strings"
	"unicode"

	"github.com/blinklabs-io/go-bip39/wordlists"
)

// Language identifies a BIP-39 word list.
type Language string

const (
	English            Language = "english"
	Spanish            Language = "spanish"
	French             Language = "french"
	Italian            Language = "italian"
	Czech              Language = "czech"
	Portuguese         Language = "portuguese"
	Japanese           Language = "japanese"
	Korean             Language = "korean"
	ChineseSimplified  Language = "chinese_simplified"
	ChineseTraditional Language = "chinese_traditional"
)

// ValidWordCounts are allowed BIP-39 mnemonic lengths.
var ValidWordCounts = []int{12, 15, 18, 21, 24}

// Dictionary holds a language word list with fast lookup structures.
type Dictionary struct {
	Language Language
	Words    []string
	Exact    map[string]int
	ByLength map[int][]indexedWord
	Fuzzy    bool
}

type indexedWord struct {
	Word  string
	Index int
}

// Registry contains all loaded BIP-39 dictionaries.
type Registry struct {
	Dictionaries []*Dictionary
	ByLanguage   map[Language]*Dictionary
}

// NewRegistry loads all supported BIP-39 languages.
func NewRegistry() *Registry {
	lists := map[Language][]string{
		English:            wordlists.English,
		Spanish:            wordlists.Spanish,
		French:             wordlists.French,
		Italian:            wordlists.Italian,
		Czech:              wordlists.Czech,
		Portuguese:         PortugueseWords,
		Japanese:           wordlists.Japanese,
		Korean:             wordlists.Korean,
		ChineseSimplified:  wordlists.ChineseSimplified,
		ChineseTraditional: wordlists.ChineseTraditional,
	}

	reg := &Registry{ByLanguage: make(map[Language]*Dictionary)}
	for lang, words := range lists {
		d := newDictionary(lang, words)
		reg.Dictionaries = append(reg.Dictionaries, d)
		reg.ByLanguage[lang] = d
	}
	return reg
}

func newDictionary(lang Language, words []string) *Dictionary {
	d := &Dictionary{
		Language: lang,
		Words:    words,
		Exact:    make(map[string]int, len(words)),
		ByLength: make(map[int][]indexedWord),
		Fuzzy:    isLatinScript(lang),
	}
	for i, w := range words {
		key := normalizeForLanguage(lang, w)
		d.Exact[key] = i
		d.ByLength[len([]rune(key))] = append(d.ByLength[len([]rune(key))], indexedWord{Word: key, Index: i})
	}
	return d
}

func isLatinScript(lang Language) bool {
	switch lang {
	case Japanese, Korean, ChineseSimplified, ChineseTraditional:
		return false
	default:
		return true
	}
}

// NormalizeToken prepares a token for dictionary lookup.
func NormalizeToken(lang Language, token string) string {
	return normalizeForLanguage(lang, token)
}

func normalizeForLanguage(lang Language, s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	switch lang {
	case Japanese, Korean, ChineseSimplified, ChineseTraditional:
		return s
	default:
		return strings.ToLower(s)
	}
}

// ResolveWord finds exact or fuzzy match in the dictionary.
func (d *Dictionary) ResolveWord(token string, maxDist int) (index int, corrected string, ok bool) {
	norm := normalizeForLanguage(d.Language, token)
	if norm == "" {
		return 0, "", false
	}
	if idx, found := d.Exact[norm]; found {
		return idx, d.Words[idx], true
	}
	if !d.Fuzzy || maxDist <= 0 {
		return 0, "", false
	}

	tokenLen := len([]rune(norm))
	limit := MaxDistanceForWord(tokenLen, maxDist)
	bestDist := limit + 1
	bestIdx := -1

	for delta := -limit; delta <= limit; delta++ {
		candidates := d.ByLength[tokenLen+delta]
		for _, cand := range candidates {
			dist := LevenshteinDistance(norm, cand.Word, limit)
			if dist <= limit && dist < bestDist {
				bestDist = dist
				bestIdx = cand.Index
				if dist == 0 {
					break
				}
			}
		}
		if bestDist == 0 {
			break
		}
	}
	if bestIdx >= 0 {
		return bestIdx, d.Words[bestIdx], true
	}
	return 0, "", false
}

// IsPotentialWord returns true if token could be a mnemonic word (exact or fuzzy).
func (d *Dictionary) IsPotentialWord(token string, maxDist int) bool {
	_, _, ok := d.ResolveWord(token, maxDist)
	return ok
}

// StripNoise removes list numbering and trailing/leading digits from tokens.
func StripNoise(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}

	// Remove common list prefixes: "1.", "1)", "(1)", "[1]", "1-", "#1"
	for len(token) > 0 {
		changed := false
		if strings.HasPrefix(token, "(") || strings.HasPrefix(token, "[") {
			if idx := strings.IndexAny(token, ")]"); idx > 0 {
				token = strings.TrimSpace(token[idx+1:])
				changed = true
			}
		}
		i := 0
		for i < len(token) && token[i] >= '0' && token[i] <= '9' {
			i++
		}
		if i > 0 {
			rest := strings.TrimSpace(token[i:])
			if rest == "" || strings.HasPrefix(rest, ".") || strings.HasPrefix(rest, ")") ||
				strings.HasPrefix(rest, "-") || strings.HasPrefix(rest, ":") {
				token = strings.TrimLeft(rest, ".):- ")
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	runes := []rune(token)
	start, end := 0, len(runes)
	for start < end && unicode.IsDigit(runes[start]) {
		start++
	}
	for end > start && unicode.IsDigit(runes[end-1]) {
		end--
	}
	token = string(runes[start:end])
	token = strings.Trim(token, ".,;:!?\"'`~@#$%^&*+=|/\\<>[]{}")
	return strings.TrimSpace(token)
}
