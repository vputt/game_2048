package campaignjson

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/cashback"
	"errors"
	"strings"
	"testing"
)

const validConfigJSON = `{
  "boardSize": 4,
  "movesLimit": 100,
  "spawnRules": [
    {"cashback": "1", "probability": "0.85"},
    {"cashback": "2", "probability": "0.15"}
  ],
  "maxRewardCashback": "32",
  "maxRewardAllowedRate": "0.20",
  "rewards": [
    {"cashback": "32", "name": "maximum"},
    {"cashback": "1", "name": "starter"},
    {"cashback": "8", "name": "silver"},
    {"cashback": "2", "name": "basic"},
    {"cashback": "16", "name": "gold"},
    {"cashback": "4", "name": "bronze"}
  ]
}`

func TestDecodeValidConfig(t *testing.T) {
	config, err := Decode(strings.NewReader(validConfigJSON))
	if err != nil {
		t.Fatalf("Decode() вернул неожиданную ошибку: %v", err)
	}

	if config.MovesLimit != 100 {
		t.Errorf("MovesLimit = %d, ожидалось 100", config.MovesLimit)
	}
	if config.BoardSize != 4 {
		t.Errorf("BoardSize = %d, ожидалось 4", config.BoardSize)
	}
	if len(config.SpawnRules) != 2 {
		t.Fatalf("получено правил появления: %d, ожидалось 2", len(config.SpawnRules))
	}
	if config.SpawnRules[0].Cashback.Value() != 1 || config.SpawnRules[0].Probability.String() != "0.85" {
		t.Errorf("первое правило появления = %+v, ожидались cashback=1 и probability=0.85", config.SpawnRules[0])
	}
	if config.MaxRewardCashback.Value() != 32 {
		t.Errorf("MaxRewardCashback = %d, ожидалось 32", config.MaxRewardCashback.Value())
	}
	if config.MaxRewardAllowedRate.String() != "0.2" {
		t.Errorf("MaxRewardAllowedRate = %s, ожидалось 0.2", config.MaxRewardAllowedRate.String())
	}
	if len(config.Rewards) != 6 {
		t.Fatalf("получено наград: %d, ожидалось 6", len(config.Rewards))
	}
	for index, reward := range config.Rewards {
		want := uint32(1) << index
		if reward.Cashback.Value() != want {
			t.Errorf("Rewards[%d].Cashback = %d, ожидалось %d", index, reward.Cashback.Value(), want)
		}
	}
}

func TestDecodeRejectsInvalidBoardSize(t *testing.T) {
	input := strings.Replace(validConfigJSON, `"boardSize": 4`, `"boardSize": 1`, 1)

	_, err := Decode(strings.NewReader(input))
	if !errors.Is(err, campaign.ErrInvalidBoardSize) {
		t.Fatalf("Decode() вернул ошибку %v, ожидалась %v", err, campaign.ErrInvalidBoardSize)
	}
}

func TestDecodeRejectsInvalidMovesLimit(t *testing.T) {
	tests := []string{"0", "-1"}
	for _, movesLimit := range tests {
		t.Run(movesLimit, func(t *testing.T) {
			input := strings.Replace(validConfigJSON, `"movesLimit": 100`, `"movesLimit": `+movesLimit, 1)
			_, err := Decode(strings.NewReader(input))
			if !errors.Is(err, campaign.ErrInvalidMovesLimit) {
				t.Fatalf("Decode() вернул ошибку %v, ожидалась %v", err, campaign.ErrInvalidMovesLimit)
			}
		})
	}
}

func TestDecodeRejectsEmptySpawnRules(t *testing.T) {
	input := strings.Replace(
		validConfigJSON,
		`"spawnRules": [
    {"cashback": "1", "probability": "0.85"},
    {"cashback": "2", "probability": "0.15"}
  ]`,
		`"spawnRules": []`,
		1,
	)

	_, err := Decode(strings.NewReader(input))
	if !errors.Is(err, campaign.ErrEmptySpawnRules) {
		t.Fatalf("Decode() вернул ошибку %v, ожидалась %v", err, campaign.ErrEmptySpawnRules)
	}
}

func TestDecodeRejectsInvalidProbabilitySum(t *testing.T) {
	input := strings.Replace(validConfigJSON, `"probability": "0.15"`, `"probability": "0.14"`, 1)

	_, err := Decode(strings.NewReader(input))
	if !errors.Is(err, campaign.ErrInvalidProbabilitySum) {
		t.Fatalf("Decode() вернул ошибку %v, ожидалась %v", err, campaign.ErrInvalidProbabilitySum)
	}
}

func TestDecodeRejectsInvalidProbability(t *testing.T) {
	tests := []string{"-0.1", "1.1", "0.1234567", "1/2", "abc"}
	for _, probability := range tests {
		t.Run(probability, func(t *testing.T) {
			input := strings.Replace(validConfigJSON, `"probability": "0.85"`, `"probability": "`+probability+`"`, 1)
			_, err := Decode(strings.NewReader(input))
			if !errors.Is(err, campaign.ErrInvalidProbability) {
				t.Fatalf("Decode() вернул ошибку %v, ожидалась %v", err, campaign.ErrInvalidProbability)
			}
		})
	}
}

func TestDecodeRejectsInvalidCashback(t *testing.T) {
	tests := []struct {
		name string
		old  string
		new  string
	}{
		{name: "правило появления", old: `"cashback": "1"`, new: `"cashback": "3"`},
		{name: "максимальная награда", old: `"maxRewardCashback": "32"`, new: `"maxRewardCashback": "3"`},
		{name: "таблица наград", old: `"cashback": "8", "name": "silver"`, new: `"cashback": "3", "name": "silver"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.Replace(validConfigJSON, tt.old, tt.new, 1)
			_, err := Decode(strings.NewReader(input))
			if !errors.Is(err, cashback.ErrInvalidLevel) {
				t.Fatalf("Decode() вернул ошибку %v, ожидалась %v", err, cashback.ErrInvalidLevel)
			}
		})
	}
}

func TestDecodeRejectsIncompleteRewardTable(t *testing.T) {
	input := strings.Replace(validConfigJSON, `    {"cashback": "8", "name": "silver"},
`, "", 1)

	_, err := Decode(strings.NewReader(input))
	if !errors.Is(err, campaign.ErrInvalidRewardTable) {
		t.Fatalf("Decode() вернул ошибку %v, ожидалась %v", err, campaign.ErrInvalidRewardTable)
	}
}

func TestDecodeRejectsUnknownField(t *testing.T) {
	input := strings.Replace(validConfigJSON, `"movesLimit": 100`, `"unknown": true, "movesLimit": 100`, 1)

	if _, err := Decode(strings.NewReader(input)); err == nil {
		t.Fatal("Decode() должен отклонять неизвестные поля")
	}
}

func TestDecodeRejectsMalformedJSON(t *testing.T) {
	if _, err := Decode(strings.NewReader(`{"movesLimit":`)); err == nil {
		t.Fatal("Decode() должен отклонять некорректный JSON")
	}
}

func TestDecodeRejectsSecondJSONValue(t *testing.T) {
	input := validConfigJSON + ` {"movesLimit": 10}`

	if _, err := Decode(strings.NewReader(input)); err == nil {
		t.Fatal("Decode() должен отклонять второй JSON-объект")
	}
}

func TestDecodeRejectsNonStringExactValues(t *testing.T) {
	tests := []struct {
		name string
		old  string
		new  string
	}{
		{name: "cashback числом", old: `"maxRewardCashback": "32"`, new: `"maxRewardCashback": 32`},
		{name: "вероятность числом", old: `"maxRewardAllowedRate": "0.20"`, new: `"maxRewardAllowedRate": 0.20`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.Replace(validConfigJSON, tt.old, tt.new, 1)
			if _, err := Decode(strings.NewReader(input)); err == nil {
				t.Fatal("Decode() должен требовать строковое представление точного значения")
			}
		})
	}
}
