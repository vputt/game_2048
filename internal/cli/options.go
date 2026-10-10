package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// Options содержит параметры запуска консольного приложения
type Options struct {
	ConfigPath string
	Seed       uint64
}

// ParseOptions разбирает аргументы командной строки
func ParseOptions(args []string, output io.Writer) (Options, error) {
	options := Options{Seed: 1}

	flags := flag.NewFlagSet("cashback-merge", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.StringVar(&options.ConfigPath, "config", "", "path to campaign JSON configuration")
	flags.Uint64Var(&options.Seed, "seed", options.Seed, "random seed for the initial state")

	if err := flags.Parse(args); err != nil {
		return Options{}, err
	}
	if flags.NArg() != 0 {
		return Options{}, fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if options.ConfigPath == "" {
		return Options{}, errors.New("config path is required: use -config <path>")
	}

	return options, nil
}
