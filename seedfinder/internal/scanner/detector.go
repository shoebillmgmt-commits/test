package scanner

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/seedfinder/seedfinder/internal/mnemonic"
)

var (
	splitRe = regexp.MustCompile(`[\s,;|\t/\\]+`)
)

// Tokenize extracts normalized word tokens from text using multiple strategies.
func Tokenize(text string) []string {
	if text == "" {
		return nil
	}

	seen := make(map[string]struct{})
	var tokens []string
	add := func(t string) {
		t = mnemonic.StripNoise(t)
		if t == "" || len([]rune(t)) > 32 {
			return
		}
		if _, ok := seen[t]; ok {
			return
		}
		seen[t] = struct{}{}
		tokens = append(tokens, t)
	}

	// Strategy 1: split by common separators in full text
	for _, part := range splitRe.Split(text, -1) {
		add(part)
	}

	// Strategy 2: each line (column layout — one word per line)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 1 {
			add(fields[0])
		} else if len(fields) <= 3 {
			for _, f := range fields {
				add(f)
			}
		}
	}

	// Strategy 3: numbered list patterns "1. word" inline
	numListRe := regexp.MustCompile(`(?i)(?:^|\s)\d{1,2}[.)-:\]]\s*([\p{L}]{2,})`)
	for _, m := range numListRe.FindAllStringSubmatch(text, -1) {
		if len(m) > 1 {
			add(m[1])
		}
	}

	return tokens
}

// BuildStreams returns multiple token streams for detection.
func BuildStreams(text string) [][]string {
	streams := make([][]string, 0, 4)

	// Full token stream from separators
	full := tokenStreamFromSplit(text)
	if len(full) > 0 {
		streams = append(streams, full)
	}

	// Column stream: one token per non-empty line
	column := tokenStreamFromLines(text)
	if len(column) > 0 {
		streams = append(streams, column)
	}

	// Raw line groups (multi-word lines treated as phrases)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		ts := tokenStreamFromSplit(line)
		if len(ts) >= 12 {
			streams = append(streams, ts)
		}
	}

	return streams
}

func tokenStreamFromSplit(text string) []string {
	parts := splitRe.Split(text, -1)
	var tokens []string
	for _, p := range parts {
		p = mnemonic.StripNoise(p)
		if p != "" && isWordLike(p) {
			tokens = append(tokens, p)
		}
	}
	return tokens
}

func tokenStreamFromLines(text string) []string {
	var tokens []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		var word string
		switch len(fields) {
		case 1:
			word = mnemonic.StripNoise(fields[0])
		case 2:
			word = mnemonic.StripNoise(fields[1])
		default:
			continue
		}
		if word != "" && isWordLike(word) {
			tokens = append(tokens, word)
		}
	}
	return tokens
}

func isWordLike(s string) bool {
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters >= 2
}

// FindCandidates runs sliding window detection over token streams.
func FindCandidates(text string, validator *mnemonic.Validator) []*mnemonic.Match {
	streams := BuildStreams(text)
	seen := make(map[string]struct{})
	var matches []*mnemonic.Match

	for _, stream := range streams {
		for _, count := range mnemonic.ValidWordCounts {
			if len(stream) < count {
				continue
			}
			for i := 0; i <= len(stream)-count; i++ {
				window := stream[i : i+count]
				if match, ok := validator.ValidateSequence(window); ok {
					if _, exists := seen[match.Phrase]; !exists {
						seen[match.Phrase] = struct{}{}
						matches = append(matches, match)
					}
				}
			}
		}
	}

	// Inline phrase patterns with various separators
	inlineMatches := findInlinePhrases(text, validator)
	for _, m := range inlineMatches {
		if _, exists := seen[m.Phrase]; !exists {
			seen[m.Phrase] = struct{}{}
			matches = append(matches, m)
		}
	}

	return matches
}

var inlineSepPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)([\p{L}]{2,}(?:[\s,;|]+[\p{L}]{2,}){11,23})`),
}

func findInlinePhrases(text string, validator *mnemonic.Validator) []*mnemonic.Match {
	var matches []*mnemonic.Match
	seen := make(map[string]struct{})

	for _, re := range inlineSepPatterns {
		for _, m := range re.FindAllString(text, -1) {
			tokens := tokenStreamFromSplit(m)
			for _, count := range mnemonic.ValidWordCounts {
				if len(tokens) != count {
					continue
				}
				if match, ok := validator.ValidateSequence(tokens); ok {
					if _, exists := seen[match.Phrase]; !exists {
						seen[match.Phrase] = struct{}{}
						matches = append(matches, match)
					}
				}
			}
		}
	}
	return matches
}
