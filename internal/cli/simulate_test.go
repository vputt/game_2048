package cli

import (
	"bytes"
	"cashbackmerge/internal/strategy"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStrategyFactoryCreatesGreedyScore(t *testing.T) {
	factory, err := strategyFactory(greedyScoreStrategy)
	if err != nil {
		t.Fatalf("strategyFactory() вернул неожиданную ошибку: %v", err)
	}
	if factory.Name != greedyScoreStrategy {
		t.Errorf("Name = %q, ожидалось %q", factory.Name, greedyScoreStrategy)
	}
	if _, ok := factory.Create(42).(*strategy.GreedyScore); !ok {
		t.Errorf("Create() создал стратегию типа %T, ожидался *strategy.GreedyScore", factory.Create(42))
	}
}

func TestRunSimulationCreatesReproducibleJSONReport(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "campaign.json")
	const configJSON = `{
		"boardSize": 4,
		"movesLimit": 3,
		"spawnRules": [{"cashback": "1", "probability": "1"}],
		"maxRewardCashback": "2",
		"maxRewardAllowedRate": "1",
		"rewards": [
			{"cashback": "1", "name": "starter"},
			{"cashback": "2", "name": "maximum"}
		]
	}`
	if err := os.WriteFile(configPath, []byte(configJSON), 0o600); err != nil {
		t.Fatalf("WriteFile() вернул неожиданную ошибку: %v", err)
	}

	firstPath := filepath.Join(tempDir, "first.json")
	secondPath := filepath.Join(tempDir, "second.json")
	baseOptions := SimulateOptions{
		ConfigPath: configPath,
		Players:    5,
		Strategy:   defaultStrategy,
		Seed:       42,
	}

	firstOptions := baseOptions
	firstOptions.OutputPath = firstPath
	if err := Run(&bytes.Buffer{}, Options{Command: CommandSimulate, Simulate: firstOptions}); err != nil {
		t.Fatalf("первый Run() вернул неожиданную ошибку: %v", err)
	}

	secondOptions := baseOptions
	secondOptions.OutputPath = secondPath
	if err := Run(&bytes.Buffer{}, Options{Command: CommandSimulate, Simulate: secondOptions}); err != nil {
		t.Fatalf("второй Run() вернул неожиданную ошибку: %v", err)
	}

	firstJSON, err := os.ReadFile(firstPath) //nolint:gosec // Путь создан самим тестом в t.TempDir()
	if err != nil {
		t.Fatalf("ReadFile() вернул неожиданную ошибку: %v", err)
	}
	secondJSON, err := os.ReadFile(secondPath) //nolint:gosec // Путь создан самим тестом в t.TempDir()
	if err != nil {
		t.Fatalf("ReadFile() вернул неожиданную ошибку: %v", err)
	}
	if !bytes.Equal(firstJSON, secondJSON) {
		t.Error("одинаковые параметры создали разные JSON-отчёты")
	}

	var report struct {
		Players  int    `json:"players"`
		Seed     uint64 `json:"seed"`
		Strategy string `json:"strategy"`
		Status   string `json:"status"`
	}
	if err = json.Unmarshal(firstJSON, &report); err != nil {
		t.Fatalf("отчёт содержит невалидный JSON: %v", err)
	}
	if report.Players != 5 || report.Seed != 42 || report.Strategy != defaultStrategy || report.Status != "OK" {
		t.Errorf("неожиданные метаданные отчёта: %+v", report)
	}
}
