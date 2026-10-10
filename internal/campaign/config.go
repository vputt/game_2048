// Package campaign содержит доменную модель промокампании Cashback Merge
package campaign

import (
	"cashbackmerge/internal/cashback"
	"sort"
	"strings"
)

// SpawnRule задаёт уровень и точную вероятность появления новой плитки
type SpawnRule struct {
	Cashback    cashback.Level
	Probability Probability
}

// Reward сопоставляет максимальной достигнутой плитке название награды
type Reward struct {
	Cashback cashback.Level
	Name     string
}

// Config содержит проверенные правила одной промокампании
type Config struct {
	MovesLimit           int
	SpawnRules           []SpawnRule
	MaxRewardCashback    cashback.Level
	MaxRewardAllowedRate Probability
	Rewards              []Reward
}

// NewConfig создаёт конфигурацию кампании после проверки всех доменных инвариантов
func NewConfig(
	movesLimit int,
	spawnRules []SpawnRule,
	maxRewardCashback cashback.Level,
	maxRewardAllowedRate Probability,
	rewards []Reward,
) (Config, error) {
	if movesLimit <= 0 {
		return Config{}, ErrInvalidMovesLimit
	}
	if len(spawnRules) == 0 {
		return Config{}, ErrEmptySpawnRules
	}

	var sum uint32
	uniqueSpawnLevels := make(map[cashback.Level]struct{}, len(spawnRules))
	for _, rule := range spawnRules {
		if rule.Cashback.IsEmpty() {
			return Config{}, cashback.ErrInvalidLevel
		}
		if _, exists := uniqueSpawnLevels[rule.Cashback]; exists {
			return Config{}, ErrDuplicateSpawnLevel
		}
		uniqueSpawnLevels[rule.Cashback] = struct{}{}

		units := rule.Probability.Units()
		if units > probabilityScale-sum {
			return Config{}, ErrInvalidProbabilitySum
		}
		sum += units
	}

	if sum != probabilityScale {
		return Config{}, ErrInvalidProbabilitySum
	}

	if maxRewardCashback.IsEmpty() {
		return Config{}, cashback.ErrInvalidLevel
	}

	if len(rewards) == 0 {
		return Config{}, ErrInvalidRewardTable
	}

	rewardsCopy := append([]Reward(nil), rewards...)
	sort.Slice(rewardsCopy, func(i, j int) bool {
		return rewardsCopy[i].Cashback.Value() < rewardsCopy[j].Cashback.Value()
	})

	expectedLevel := uint32(1)
	maxRewardLevel := maxRewardCashback.Value()
	tableComplete := false
	for index, reward := range rewardsCopy {
		if reward.Cashback.IsEmpty() || strings.TrimSpace(reward.Name) == "" {
			return Config{}, ErrInvalidRewardTable
		}
		if reward.Cashback.Value() != expectedLevel {
			return Config{}, ErrInvalidRewardTable
		}

		if expectedLevel == maxRewardLevel {
			tableComplete = index == len(rewardsCopy)-1
			break
		}
		expectedLevel *= 2
	}

	if !tableComplete {
		return Config{}, ErrInvalidRewardTable
	}

	return Config{
		MovesLimit:           movesLimit,
		SpawnRules:           append([]SpawnRule(nil), spawnRules...),
		MaxRewardCashback:    maxRewardCashback,
		MaxRewardAllowedRate: maxRewardAllowedRate,
		Rewards:              rewardsCopy,
	}, nil
}
