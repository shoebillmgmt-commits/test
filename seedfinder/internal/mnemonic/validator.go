package mnemonic

import (
	"crypto/sha256"
	"encoding/binary"
	"math/big"
	"strings"
)

var (
	last11BitsMask  = big.NewInt(2047)
	shift11BitsMask = big.NewInt(2048)
	bigOne          = big.NewInt(1)
	bigTwo          = big.NewInt(2)

	wordLengthChecksumMasks = map[int]*big.Int{
		12: big.NewInt(15),
		15: big.NewInt(31),
		18: big.NewInt(63),
		21: big.NewInt(127),
		24: big.NewInt(255),
	}
	wordLengthChecksumShift = map[int]*big.Int{
		12: big.NewInt(16),
		15: big.NewInt(8),
		18: big.NewInt(4),
		21: big.NewInt(2),
	}
)

// Match represents a validated mnemonic phrase.
type Match struct {
	Phrase   string
	Language Language
	Corrected bool
}

// Validator validates mnemonic candidates across all languages.
type Validator struct {
	Registry *Registry
	MaxDist  int
	Fuzzy    bool
}

// NewValidator creates a validator with fuzzy matching settings.
func NewValidator(reg *Registry, fuzzy bool, maxDist int) *Validator {
	if maxDist <= 0 {
		maxDist = 2
	}
	return &Validator{Registry: reg, MaxDist: maxDist, Fuzzy: fuzzy}
}

// ValidateSequence checks if tokens form a valid BIP-39 mnemonic in any language.
func (v *Validator) ValidateSequence(tokens []string) (*Match, bool) {
	count := len(tokens)
	if !isValidCount(count) {
		return nil, false
	}

	maxDist := 0
	if v.Fuzzy {
		maxDist = v.MaxDist
	}

	for _, dict := range v.Registry.Dictionaries {
		cleanTokens := make([]string, count)
		for i, token := range tokens {
			clean := StripNoise(token)
			if clean == "" {
				cleanTokens = nil
				break
			}
			cleanTokens[i] = clean
		}
		if cleanTokens == nil {
			continue
		}

		if match, ok := v.validateWithDict(dict, cleanTokens, maxDist); ok {
			return match, true
		}
	}
	return nil, false
}

func (v *Validator) validateWithDict(dict *Dictionary, tokens []string, maxDist int) (*Match, bool) {
	candidateLists := make([][]wordCandidate, len(tokens))
	for i, token := range tokens {
		cands := dict.ResolveWordCandidates(token, maxDist)
		if len(cands) == 0 {
			return nil, false
		}
		// Limit candidates per token for performance
		if len(cands) > 8 {
			cands = cands[:8]
		}
		candidateLists[i] = cands
	}

	indices := make([]int, len(tokens))
	words := make([]string, len(tokens))

	var try func(pos int, corrected bool) (*Match, bool)
	try = func(pos int, corrected bool) (*Match, bool) {
		if pos == len(tokens) {
			idxCopy := append([]int(nil), indices...)
			if validateChecksum(idxCopy) {
				return &Match{
					Phrase:    strings.Join(words, " "),
					Language:  dict.Language,
					Corrected: corrected,
				}, true
			}
			return nil, false
		}

		for _, cand := range candidateLists[pos] {
			indices[pos] = cand.Index
			words[pos] = cand.Word
			wasCorrected := corrected || cand.Distance > 0 || tokens[pos] != cand.Word
			if m, ok := try(pos+1, wasCorrected); ok {
				return m, true
			}
		}
		return nil, false
	}

	return try(0, false)
}

func isValidCount(n int) bool {
	return n >= 12 && n <= 24 && n%3 == 0
}

func validateChecksum(indices []int) bool {
	b := big.NewInt(0)
	for _, idx := range indices {
		var wordBytes [2]byte
		binary.BigEndian.PutUint16(wordBytes[:], uint16(idx))
		b = b.Mul(b, shift11BitsMask)
		b = b.Or(b, big.NewInt(0).SetBytes(wordBytes[:]))
	}

	checksum := big.NewInt(0)
	mask := wordLengthChecksumMasks[len(indices)]
	checksum = checksum.And(b, mask)
	b.Div(b, big.NewInt(0).Add(mask, bigOne))

	entropy := padByteSlice(b.Bytes(), len(indices)/3*4)
	entropyChecksumBytes := computeChecksum(entropy)
	entropyChecksum := big.NewInt(int64(entropyChecksumBytes[0]))
	if l := len(indices); l != 24 {
		entropyChecksum.Div(entropyChecksum, wordLengthChecksumShift[l])
	}
	return checksum.Cmp(entropyChecksum) == 0
}

func computeChecksum(data []byte) []byte {
	hasher := sha256.New()
	hasher.Write(data)
	return hasher.Sum(nil)
}

func padByteSlice(slice []byte, length int) []byte {
	offset := length - len(slice)
	if offset <= 0 {
		return slice
	}
	newSlice := make([]byte, length)
	copy(newSlice[offset:], slice)
	return newSlice
}
