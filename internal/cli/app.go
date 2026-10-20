// Package cli реализует консольный интерфейс Cashback Merge
package cli

import (
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/textview"
	"fmt"
	"io"
)

// Run выполняет выбранную команду
func Run(output io.Writer, options Options) error {
	switch options.Command {
	case CommandPlay:
		return runPlay(output, options.Play)
	case CommandSimulate:
		return runSimulation(options.Simulate)
	default:
		return fmt.Errorf("unknown command %q", options.Command)
	}
}

// runPlay создаёт одну игру и выводит её начальное поле
func runPlay(output io.Writer, options PlayOptions) error {
	config, err := loadConfig(options.ConfigPath)
	if err != nil {
		return err
	}

	currentGame, err := game.NewGame(config, options.Seed)
	if err != nil {
		return fmt.Errorf("create game: %w", err)
	}
	state := currentGame.State()

	if err = textview.RenderBoard(output, state.Board()); err != nil {
		return fmt.Errorf("render initial board: %w", err)
	}
	return nil
}
