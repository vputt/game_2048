package campaign

import (
	"cashbackmerge/internal/cashback"
	"errors"
	"reflect"
	"strconv"
	"testing"
)

func TestRewardForReturnsExactReward(t *testing.T) {
	config := newRewardTestConfig(t)

	tests := []struct {
		level uint32
		name  string
	}{
		{level: 1, name: "starter"},
		{level: 2, name: "basic"},
		{level: 4, name: "bronze"},
		{level: 8, name: "silver"},
		{level: 16, name: "gold"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level := mustLevel(t, tt.level)

			got, err := config.RewardFor(level)
			if err != nil {
				t.Fatalf("RewardFor(%d) вернул неожиданную ошибку: %v", tt.level, err)
			}
			if got.Cashback != level || got.Name != tt.name {
				t.Errorf("RewardFor(%d) = %+v, ожидалось Cashback=%d, Name=%q", tt.level, got, tt.level, tt.name)
			}
		})
	}
}

func TestRewardForReturnsMaximumRewardAtThreshold(t *testing.T) {
	config := newRewardTestConfig(t)
	level32 := mustLevel(t, 32)

	got, err := config.RewardFor(level32)
	if err != nil {
		t.Fatalf("RewardFor(32) вернул неожиданную ошибку: %v", err)
	}
	if got.Cashback != level32 || got.Name != "maximum" {
		t.Errorf("RewardFor(32) = %+v, ожидалось Cashback=32, Name=%q", got, "maximum")
	}
}

func TestRewardForCapsLevelsAboveMaximum(t *testing.T) {
	config := newRewardTestConfig(t)
	level32 := mustLevel(t, 32)

	for _, value := range []uint32{64, 128} {
		t.Run(strconv.FormatUint(uint64(value), 10), func(t *testing.T) {
			got, err := config.RewardFor(mustLevel(t, value))
			if err != nil {
				t.Fatalf("RewardFor(%d) вернул неожиданную ошибку: %v", value, err)
			}
			if got.Cashback != level32 || got.Name != "maximum" {
				t.Errorf("RewardFor(%d) = %+v, ожидалось Cashback=32, Name=%q", value, got, "maximum")
			}
		})
	}
}

func TestRewardForRejectsEmptyLevel(t *testing.T) {
	config := newRewardTestConfig(t)

	_, err := config.RewardFor(cashback.Level{})
	if !errors.Is(err, cashback.ErrInvalidLevel) {
		t.Fatalf("RewardFor() вернул ошибку %v, ожидалась %v", err, cashback.ErrInvalidLevel)
	}
}

func TestRewardForRejectsInvalidRewardTable(t *testing.T) {
	level1 := mustLevel(t, 1)
	level4 := mustLevel(t, 4)

	tests := []struct {
		name   string
		config Config
	}{
		{name: "empty config", config: Config{}},
		{
			name: "inconsistent table",
			config: Config{
				MaxRewardCashback: level4,
				Rewards: []Reward{
					{Cashback: level1, Name: "starter"},
					{Cashback: level4, Name: "bronze"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.config.RewardFor(level1)
			if !errors.Is(err, ErrInvalidRewardTable) {
				t.Fatalf("RewardFor() вернул ошибку %v, ожидалась %v", err, ErrInvalidRewardTable)
			}
		})
	}
}

func TestRewardForDoesNotModifyRewards(t *testing.T) {
	config := newRewardTestConfig(t)
	want := append([]Reward(nil), config.Rewards...)

	for _, value := range []uint32{1, 8, 32, 128} {
		_, err := config.RewardFor(mustLevel(t, value))
		if err != nil {
			t.Fatalf("RewardFor(%d) вернул неожиданную ошибку: %v", value, err)
		}
	}

	if !reflect.DeepEqual(config.Rewards, want) {
		t.Errorf("RewardFor() изменил Config.Rewards: получено %+v, ожидалось %+v", config.Rewards, want)
	}
}

func newRewardTestConfig(t *testing.T) Config {
	t.Helper()

	config, err := NewConfig(4, 10, []SpawnRule{{Cashback: mustLevel(t, 1), Probability: mustProbability(t, ProbabilityScale)}},
		mustLevel(t, 32), mustProbability(t, ProbabilityScale),
		[]Reward{
			{Cashback: mustLevel(t, 1), Name: "starter"},
			{Cashback: mustLevel(t, 2), Name: "basic"},
			{Cashback: mustLevel(t, 4), Name: "bronze"},
			{Cashback: mustLevel(t, 8), Name: "silver"},
			{Cashback: mustLevel(t, 16), Name: "gold"},
			{Cashback: mustLevel(t, 32), Name: "maximum"},
		},
	)
	if err != nil {
		t.Fatalf("NewConfig() вернул неожиданную ошибку: %v", err)
	}

	return config
}
