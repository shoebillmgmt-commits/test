package mnemonic_test

import (
	"testing"

	"github.com/seedfinder/seedfinder/internal/mnemonic"
)

func TestValidateKnownEnglishMnemonic(t *testing.T) {
	reg := mnemonic.NewRegistry()
	v := mnemonic.NewValidator(reg, false, 0)

	// BIP-39 test vector (128-bit entropy)
	phrase := "legal winner thank year wave sausage worth useful legal winner thank yellow"
	tokens := []string{
		"legal", "winner", "thank", "year", "wave", "sausage",
		"worth", "useful", "legal", "winner", "thank", "yellow",
	}
	match, ok := v.ValidateSequence(tokens)
	if !ok {
		t.Fatal("expected valid mnemonic")
	}
	if match.Phrase != phrase {
		t.Fatalf("phrase mismatch:\n got: %s\nwant: %s", match.Phrase, phrase)
	}
	if match.Language != mnemonic.English {
		t.Fatalf("expected english, got %s", match.Language)
	}
}

func TestFuzzyTypoCorrection(t *testing.T) {
	reg := mnemonic.NewRegistry()
	v := mnemonic.NewValidator(reg, true, 2)

	tokens := []string{
		"legal", "winner", "thank", "year", "wave", "sausge",
		"worth", "useful", "legal", "winner", "thank", "yelow",
	}
	match, ok := v.ValidateSequence(tokens)
	if !ok {
		t.Fatal("expected fuzzy match for legal typo")
	}
	if !match.Corrected {
		t.Fatal("expected corrected flag")
	}
}

func TestLevenshtein(t *testing.T) {
	if d := mnemonic.LevenshteinDistance("cristal", "crystal", 2); d != 1 {
		t.Fatalf("expected distance 1, got %d", d)
	}
}

func TestStripNoise(t *testing.T) {
	cases := map[string]string{
		"1. abandon":  "abandon",
		"12) ability": "ability",
		"(3) able":    "able",
		"abandon1":    "abandon",
	}
	for input, want := range cases {
		got := mnemonic.StripNoise(input)
		if got != want {
			t.Fatalf("%q => %q, want %q", input, got, want)
		}
	}
}
