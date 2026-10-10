package cli

import (
	"bytes"
	"errors"
	"flag"
	"testing"
)

func TestParseOptions(t *testing.T) {
	t.Parallel()

	options, err := ParseOptions([]string{"-config", "campaign.json", "-seed", "42"}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("ParseOptions() вернул неожиданную ошибку: %v", err)
	}
	if options.ConfigPath != "campaign.json" {
		t.Errorf("ConfigPath = %q, ожидалось %q", options.ConfigPath, "campaign.json")
	}
	if options.Seed != 42 {
		t.Errorf("Seed = %d, ожидалось 42", options.Seed)
	}
}

func TestParseOptionsRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{name: "missing config", args: nil},
		{name: "unexpected positional argument", args: []string{"-config", "campaign.json", "extra"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if _, err := ParseOptions(test.args, &bytes.Buffer{}); err == nil {
				t.Fatal("ParseOptions() должен вернуть ошибку")
			}
		})
	}
}

func TestParseOptionsHelp(t *testing.T) {
	t.Parallel()

	_, err := ParseOptions([]string{"--help"}, &bytes.Buffer{})
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("ParseOptions() вернул ошибку %v, ожидалась %v", err, flag.ErrHelp)
	}
}
