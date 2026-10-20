package campaign

import (
	"cashbackmerge/internal/cashback"
	"errors"
	"testing"
)

func TestNewConfigSortsRewardsAndCopiesInput(t *testing.T) {
	level1 := mustLevel(t, 1)
	level2 := mustLevel(t, 2)
	level4 := mustLevel(t, 4)
	half := mustProbability(t, 500_000)

	spawnRules := []SpawnRule{
		{Cashback: level1, Probability: half},
		{Cashback: level2, Probability: half},
	}
	rewards := []Reward{
		{Cashback: level4, Name: "gold"},
		{Cashback: level1, Name: "starter"},
		{Cashback: level2, Name: "silver"},
	}

	config, err := NewConfig(4, 10, spawnRules, level4, half, rewards)
	if err != nil {
		t.Fatalf("NewConfig() вернул неожиданную ошибку: %v", err)
	}
	if config.BoardSize != 4 {
		t.Errorf("BoardSize = %d, ожидалось 4", config.BoardSize)
	}

	for index, want := range []uint32{1, 2, 4} {
		if got := config.Rewards[index].Cashback.Value(); got != want {
			t.Errorf("Rewards[%d].Cashback = %d, ожидалось %d", index, got, want)
		}
	}

	spawnRules[0] = SpawnRule{}
	rewards[0] = Reward{}
	if config.SpawnRules[0].Cashback.Value() != 1 {
		t.Error("Config.SpawnRules изменился после изменения входного среза")
	}
	if config.Rewards[2].Cashback.Value() != 4 {
		t.Error("Config.Rewards изменился после изменения входного среза")
	}
}

func TestNewConfigRejectsInvalidBoardSize(t *testing.T) {
	for _, boardSize := range []int{MinBoardSize - 1, MaxBoardSize + 1} {
		_, err := NewConfig(boardSize, 1, nil, cashback.Level{}, Probability{}, nil)
		if !errors.Is(err, ErrInvalidBoardSize) {
			t.Fatalf("NewConfig() с размером %d вернул ошибку %v, ожидалась %v", boardSize, err, ErrInvalidBoardSize)
		}
	}
}

func TestNewConfigRejectsInvalidRewardTable(t *testing.T) {
	level1 := mustLevel(t, 1)
	level2 := mustLevel(t, 2)
	level4 := mustLevel(t, 4)
	one := mustProbability(t, ProbabilityScale)
	spawnRules := []SpawnRule{{Cashback: level1, Probability: one}}

	tests := []struct {
		name    string
		rewards []Reward
	}{
		{name: "empty", rewards: nil},
		{name: "missing level", rewards: []Reward{{level1, "one"}, {level4, "four"}}},
		{name: "duplicate level", rewards: []Reward{{level1, "one"}, {level2, "two"}, {level2, "again"}, {level4, "four"}}},
		{name: "level above maximum", rewards: []Reward{{level1, "one"}, {level2, "two"}, {level4, "four"}, {mustLevel(t, 8), "eight"}}},
		{name: "empty name", rewards: []Reward{{level1, "one"}, {level2, " "}, {level4, "four"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewConfig(4, 10, spawnRules, level4, one, tt.rewards)
			if !errors.Is(err, ErrInvalidRewardTable) {
				t.Fatalf("NewConfig() вернул ошибку %v, ожидалась %v", err, ErrInvalidRewardTable)
			}
		})
	}
}

func TestNewConfigRejectsEmptyMaxRewardCashback(t *testing.T) {
	level1 := mustLevel(t, 1)
	one := mustProbability(t, ProbabilityScale)

	_, err := NewConfig(
		4,
		10,
		[]SpawnRule{{Cashback: level1, Probability: one}},
		cashback.Level{},
		one,
		[]Reward{{Cashback: level1, Name: "one"}},
	)
	if !errors.Is(err, cashback.ErrInvalidLevel) {
		t.Fatalf("NewConfig() вернул ошибку %v, ожидалась %v", err, cashback.ErrInvalidLevel)
	}
}

func TestNewConfigRejectsDuplicateSpawnLevel(t *testing.T) {
	level1 := mustLevel(t, 1)
	half := mustProbability(t, ProbabilityScale/2)
	one := mustProbability(t, ProbabilityScale)

	_, err := NewConfig(
		4,
		10,
		[]SpawnRule{
			{Cashback: level1, Probability: half},
			{Cashback: level1, Probability: half},
		},
		level1,
		one,
		[]Reward{{Cashback: level1, Name: "one"}},
	)
	if !errors.Is(err, ErrDuplicateSpawnLevel) {
		t.Fatalf("NewConfig() вернул ошибку %v, ожидалась %v", err, ErrDuplicateSpawnLevel)
	}
}

func mustLevel(t *testing.T, value uint32) cashback.Level {
	t.Helper()
	level, err := cashback.NewLevel(value)
	if err != nil {
		t.Fatalf("NewLevel(%d): %v", value, err)
	}
	return level
}

func mustProbability(t *testing.T, units uint32) Probability {
	t.Helper()
	probability, err := NewProbability(units)
	if err != nil {
		t.Fatalf("NewProbability(%d): %v", units, err)
	}
	return probability
}
