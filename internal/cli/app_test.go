package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunLoadsConfigAndPrintsDeterministicInitialBoard(t *testing.T) {
	const configJSON = `{
		"boardSize": 4,
		"movesLimit": 10,
		"spawnRules": [{"cashback": "1", "probability": "1"}],
		"maxRewardCashback": "1",
		"maxRewardAllowedRate": "1",
		"rewards": [{"cashback": "1", "name": "starter"}]
	}`

	configPath := filepath.Join(t.TempDir(), "campaign.json")
	if err := os.WriteFile(configPath, []byte(configJSON), 0o600); err != nil {
		t.Fatalf("WriteFile() вернул неожиданную ошибку: %v", err)
	}

	options := Options{
		Command: CommandPlay,
		Play: PlayOptions{
			ConfigPath: configPath,
			Seed:       42,
		},
	}
	var firstOutput bytes.Buffer
	if err := Run(&firstOutput, options); err != nil {
		t.Fatalf("первый Run() вернул неожиданную ошибку: %v", err)
	}

	var secondOutput bytes.Buffer
	if err := Run(&secondOutput, options); err != nil {
		t.Fatalf("второй Run() вернул неожиданную ошибку: %v", err)
	}
	if firstOutput.String() != secondOutput.String() {
		t.Fatalf("одинаковый seed дал разный вывод:\n%s\nи\n%s", firstOutput.String(), secondOutput.String())
	}

	fields := strings.Fields(firstOutput.String())
	if len(fields) != gameBoardCellCount {
		t.Fatalf("в выводе %d клеток, ожидалось %d", len(fields), gameBoardCellCount)
	}

	tiles := 0
	for _, field := range fields {
		if field == "1" {
			tiles++
		}
	}
	if tiles != initialTileCount {
		t.Errorf("в выводе %d начальных плиток, ожидалось %d", tiles, initialTileCount)
	}
}

const (
	gameBoardCellCount = 16
	initialTileCount   = 2
)
