package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

const (
	defaultSeed         uint64 = 1
	defaultStrategy            = "random"
	greedyScoreStrategy        = "greedy-score"

	// CommandPlay запускает одну игру
	CommandPlay Command = "play"
	// CommandSimulate запускает пакетную симуляцию
	CommandSimulate Command = "simulate"
)

// Command определяет пользовательский сценарий CLI
type Command string

// PlayOptions содержит параметры запуска одной игры
type PlayOptions struct {
	ConfigPath string
	Seed       uint64
}

// SimulateOptions содержит параметры пакетной симуляции
type SimulateOptions struct {
	ConfigPath string
	Players    int
	Strategy   string
	Seed       uint64
	OutputPath string
}

// Options содержит выбранную команду и её параметры
type Options struct {
	Command  Command
	Play     PlayOptions
	Simulate SimulateOptions
}

// ParseOptions разбирает команду и её аргументы
func ParseOptions(args []string, output io.Writer) (Options, error) {
	if len(args) == 0 {
		return Options{}, errors.New("command is required: use play or simulate")
	}

	switch args[0] {
	case string(CommandPlay):
		play, err := parsePlayOptions(args[1:], output)
		return Options{Command: CommandPlay, Play: play}, err
	case string(CommandSimulate):
		simulate, err := parseSimulateOptions(args[1:], output)
		return Options{Command: CommandSimulate, Simulate: simulate}, err
	case "-h", "--help":
		printUsage(output)

		return Options{}, flag.ErrHelp
	default:
		return Options{}, fmt.Errorf("unknown command %q: use play or simulate", args[0])
	}
}

func printUsage(output io.Writer) {
	_, _ = fmt.Fprintf(output, `Usage:
  cashback-merge <command> [options]

Commands:
  %s      start one game
  %s  run batch simulation

Use "cashback-merge <command> -help" for command options.
`, CommandPlay, CommandSimulate)
}

func parsePlayOptions(args []string, output io.Writer) (PlayOptions, error) {
	options := PlayOptions{Seed: defaultSeed}
	flags := flag.NewFlagSet(string(CommandPlay), flag.ContinueOnError)
	flags.SetOutput(output)
	flags.StringVar(&options.ConfigPath, "config", "", "path to campaign JSON configuration")
	flags.Uint64Var(&options.Seed, "seed", options.Seed, "random seed for the game")

	if err := flags.Parse(args); err != nil {
		return PlayOptions{}, err
	}
	if flags.NArg() != 0 {
		return PlayOptions{}, fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if strings.TrimSpace(options.ConfigPath) == "" {
		return PlayOptions{}, errors.New("config path is required: use -config <path>")
	}
	if options.ConfigPath != strings.TrimSpace(options.ConfigPath) {
		return PlayOptions{}, errors.New("config path must not have leading or trailing whitespace")
	}

	return options, nil
}

func parseSimulateOptions(args []string, output io.Writer) (SimulateOptions, error) {
	options := SimulateOptions{Seed: defaultSeed, Strategy: defaultStrategy}
	flags := flag.NewFlagSet(string(CommandSimulate), flag.ContinueOnError)
	flags.SetOutput(output)
	flags.StringVar(&options.ConfigPath, "config", "", "path to campaign JSON configuration")
	flags.IntVar(&options.Players, "players", 0, "positive number of players")
	flags.StringVar(&options.Strategy, "strategy", options.Strategy, "move strategy")
	flags.Uint64Var(&options.Seed, "seed", options.Seed, "common simulation seed")
	flags.StringVar(&options.OutputPath, "output", "", "path to output JSON report")

	if err := flags.Parse(args); err != nil {
		return SimulateOptions{}, err
	}
	if flags.NArg() != 0 {
		return SimulateOptions{}, fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if strings.TrimSpace(options.ConfigPath) == "" {
		return SimulateOptions{}, errors.New("config path is required: use -config <path>")
	}
	if options.ConfigPath != strings.TrimSpace(options.ConfigPath) {
		return SimulateOptions{}, errors.New("config path must not have leading or trailing whitespace")
	}
	if options.Players <= 0 {
		return SimulateOptions{}, errors.New("players must be positive: use -players <count>")
	}
	if strings.TrimSpace(options.OutputPath) == "" {
		return SimulateOptions{}, errors.New("output path is required: use -output <path>")
	}
	if options.OutputPath != strings.TrimSpace(options.OutputPath) {
		return SimulateOptions{}, errors.New("output path must not have leading or trailing whitespace")
	}
	if strings.TrimSpace(options.Strategy) == "" {
		return SimulateOptions{}, errors.New("strategy must not be empty")
	}
	if options.Strategy != strings.TrimSpace(options.Strategy) {
		return SimulateOptions{}, errors.New("strategy must not have leading or trailing whitespace")
	}
	if _, err := strategyFactory(options.Strategy); err != nil {
		return SimulateOptions{}, err
	}

	return options, nil
}
