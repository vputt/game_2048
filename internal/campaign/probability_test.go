package campaign

import (
	"errors"
	"testing"
)

func TestParseDecimalProbability(t *testing.T) {
	tests := []struct {
		input     string
		wantUnits uint32
		wantText  string
	}{
		{input: "0", wantUnits: 0, wantText: "0"},
		{input: "0.000001", wantUnits: 1, wantText: "0.000001"},
		{input: "0.1", wantUnits: 100_000, wantText: "0.1"},
		{input: "0.15", wantUnits: 150_000, wantText: "0.15"},
		{input: "00.5", wantUnits: 500_000, wantText: "0.5"},
		{input: "0.123456", wantUnits: 123_456, wantText: "0.123456"},
		{input: "0.850000", wantUnits: 850_000, wantText: "0.85"},
		{input: "1", wantUnits: ProbabilityScale, wantText: "1"},
		{input: "1.000000", wantUnits: ProbabilityScale, wantText: "1"},
		{input: "0001.000000", wantUnits: ProbabilityScale, wantText: "1"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			probability, err := ParseDecimalProbability(tt.input)
			if err != nil {
				t.Fatalf("ParseDecimalProbability(%q) вернул неожиданную ошибку: %v", tt.input, err)
			}
			if probability.Units() != tt.wantUnits {
				t.Errorf("Units() = %d, ожидалось %d", probability.Units(), tt.wantUnits)
			}
			if probability.String() != tt.wantText {
				t.Errorf("String() = %q, ожидалось %q", probability.String(), tt.wantText)
			}
		})
	}
}

func TestParseDecimalProbabilityRejectsInvalidValue(t *testing.T) {
	tests := []string{
		"", ".5", "0.", "-0.1", "+0.1", "1.1", "1.000001", "2", "2.0",
		"0.0000001", "0..1", "0,1", "1/2", "1e-1", "NaN", " 0.1", "0.1 ",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseDecimalProbability(input)
			if !errors.Is(err, ErrInvalidProbability) {
				t.Fatalf("ParseDecimalProbability(%q) вернул ошибку %v, ожидалась %v", input, err, ErrInvalidProbability)
			}
		})
	}
}
