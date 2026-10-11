// Package cli реализует консольный интерфейс Cashback Merge
package cli

import (
	"cashbackmerge/internal/campaignjson"
	"cashbackmerge/internal/game"
	"cashbackmerge/internal/textview"
	"fmt"
	"io"
	"os"
)

// Run загружает конфигурацию, создаёт начальное состояние и выводит поле
func Run(output io.Writer, options Options) error {
	configFile, err := os.Open(options.ConfigPath)
	if err != nil {
		return fmt.Errorf("open config: %w", err)
	}

	config, decodeErr := campaignjson.Decode(configFile)
	closeErr := configFile.Close()
	if decodeErr != nil {
		return decodeErr
	}
	if closeErr != nil {
		return fmt.Errorf("close config: %w", closeErr)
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
