package cli

import (
	"bytes"
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestParsePlayOptions(t *testing.T) {
	options, err := ParseOptions(
		[]string{"play", "-config", "campaign.json", "-seed", "42"},
		&bytes.Buffer{},
	)
	if err != nil {
		t.Fatalf("ParseOptions() вернул неожиданную ошибку: %v", err)
	}
	if options.Command != CommandPlay {
		t.Errorf("Command = %q, ожидалось %q", options.Command, CommandPlay)
	}
	if options.Play.ConfigPath != "campaign.json" || options.Play.Seed != 42 {
		t.Errorf("Play = %+v", options.Play)
	}
}

func TestParseSimulateOptions(t *testing.T) {
	options, err := ParseOptions([]string{
		"simulate",
		"-config", "campaign.json",
		"-players", "100",
		"-output", "report.json",
	}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("ParseOptions() вернул неожиданную ошибку: %v", err)
	}
	if options.Command != CommandSimulate {
		t.Errorf("Command = %q, ожидалось %q", options.Command, CommandSimulate)
	}
	want := SimulateOptions{
		ConfigPath: "campaign.json",
		Players:    100,
		Strategy:   defaultStrategy,
		Seed:       defaultSeed,
		OutputPath: "report.json",
	}
	if options.Simulate != want {
		t.Errorf("Simulate = %+v, ожидалось %+v", options.Simulate, want)
	}
}

func TestParseSimulateOptionsAcceptsGreedyScore(t *testing.T) {
	options, err := ParseOptions([]string{
		"simulate",
		"-config", "campaign.json",
		"-players", "100",
		"-strategy", greedyScoreStrategy,
		"-output", "report.json",
	}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("ParseOptions() вернул неожиданную ошибку: %v", err)
	}
	if options.Simulate.Strategy != greedyScoreStrategy {
		t.Errorf("Strategy = %q, ожидалось %q", options.Simulate.Strategy, greedyScoreStrategy)
	}
}

func TestParseOptionsRejectsInvalidArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "аргументов нет", args: nil},
		{name: "неизвестные аргмуенты", args: []string{"unknown"}},
		{name: "нет явной команды play", args: []string{"-config", "campaign.json"}},
		{name: "запуск обычной игры", args: []string{"play"}},
		{name: "флаг симуляции передан play", args: []string{"play", "-config", "campaign.json", "-players", "10"}},
		{name: "пробелы вокруг конфига play", args: []string{"play", "-config", " campaign.json "}},
		{name: "запуск симуляции с отчетом", args: []string{"simulate", "-config", "campaign.json", "-output", "report.json"}},
		{name: "запуск симуляции без отчета", args: []string{"simulate", "-config", "campaign.json", "-players", "10"}},
		{name: "пробелы вокруг конфига", args: []string{"simulate", "-config", " campaign.json ", "-players", "10", "-output", "report.json"}},
		{name: "пробелы вокруг отчета", args: []string{"simulate", "-config", "campaign.json", "-players", "10", "-output", " report.json "}},
		{name: "неизвестная стратегия", args: []string{"simulate", "-config", "campaign.json", "-players", "10", "-output", "report.json", "-strategy", "unknown"}},
		{name: "пробелы вокруг стратегии", args: []string{"simulate", "-config", "campaign.json", "-players", "10", "-output", "report.json", "-strategy", " random "}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseOptions(test.args, &bytes.Buffer{}); err == nil {
				t.Fatal("ParseOptions() должен вернуть ошибку")
			}
		})
	}
}

func TestParseOptionsHelp(t *testing.T) {
	var output bytes.Buffer
	_, err := ParseOptions([]string{"--help"}, &output)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("ParseOptions() вернул ошибку %v, ожидалась %v", err, flag.ErrHelp)
	}
	if !strings.Contains(output.String(), "cashback-merge <command> [options]") {
		t.Errorf("справка не содержит общий формат запуска: %q", output.String())
	}
}
