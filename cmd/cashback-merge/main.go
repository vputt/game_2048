// Package main implements the Cashback Merge CLI application.
package main

import (
	"cashbackmerge/internal/cli"
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {
	options, err := cli.ParseOptions(os.Args[1:], os.Stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		_, _ = fmt.Fprintf(os.Stderr, "Ошибка аргументов: %v\n", err)
		os.Exit(2)
	}

	if err := cli.Run(os.Stdout, options); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Ошибка приложения: %v\n", err)
		os.Exit(1)
	}
}
