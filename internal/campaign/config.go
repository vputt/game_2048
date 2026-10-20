// Package campaign содержит доменную модель промокампании Cashback Merge
package campaign

import (
	"cashbackmerge/internal/cashback"
	"math/bits"
	"sort"
	"strings"
)

const (
	// MinBoardSize задаёт минимальный поддерживаемый размер стороны игрового поля
	MinBoardSize = 2
	// MaxBoardSize задаёт максимальный поддерживаемый размер стороны игрового поля
	MaxBoardSize = 64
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
	BoardSize            int
	MovesLimit           int
	SpawnRules           []SpawnRule
	MaxRewardCashback    cashback.Level
	MaxRewardAllowedRate Probability
	Rewards              []Reward
}

// NewConfig создаёт конфигурацию кампании после проверки всех доменных инвариантов
func NewConfig(
	boardSize int,
	movesLimit int,
	spawnRules []SpawnRule,
	maxRewardCashback cashback.Level,
	maxRewardAllowedRate Probability,
	rewards []Reward,
) (Config, error) {
	if boardSize < MinBoardSize || boardSize > MaxBoardSize {
		return Config{}, ErrInvalidBoardSize
	}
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
		if units > ProbabilityScale-sum {
			return Config{}, ErrInvalidProbabilitySum
		}
		sum += units
	}

	if sum != ProbabilityScale {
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

	if err := validateRewardTable(maxRewardCashback, rewardsCopy); err != nil {
		return Config{}, err
	}

	return Config{
		BoardSize:            boardSize,
		MovesLimit:           movesLimit,
		SpawnRules:           append([]SpawnRule(nil), spawnRules...),
		MaxRewardCashback:    maxRewardCashback,
		MaxRewardAllowedRate: maxRewardAllowedRate,
		Rewards:              rewardsCopy,
	}, nil
}

func validateRewardTable(maxRewardCashback cashback.Level, rewards []Reward) error {
	maxValue := maxRewardCashback.Value()
	if maxValue == 0 {
		return ErrInvalidRewardTable
	}

	expectedLen := bits.TrailingZeros32(maxValue) + 1
	if len(rewards) != expectedLen {
		return ErrInvalidRewardTable
	}

	for index, reward := range rewards {
		expectedCashback := uint32(1) << index

		if reward.Cashback.Value() != expectedCashback {
			return ErrInvalidRewardTable
		}

		if strings.TrimSpace(reward.Name) == "" {
			return ErrInvalidRewardTable
		}
	}

	return nil
}
