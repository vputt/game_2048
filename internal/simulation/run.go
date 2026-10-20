package simulation

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/cashback"
	"cashbackmerge/internal/game"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
)

var (
	// ErrInvalidPlayers означает, что число игроков не положительное
	ErrInvalidPlayers = errors.New("players must be positive")
	// ErrInvalidStrategyName означает, что имя стратегии пустое
	ErrInvalidStrategyName = errors.New("strategy name must not be empty")
	// ErrNilStrategyFactory означает, что фабрика не содержит функцию создания стратегии
	ErrNilStrategyFactory = errors.New("strategy factory create function must not be nil")
	// ErrNilStrategy означает, что фабрика вернула nil вместо стратегии
	ErrNilStrategy = errors.New("strategy factory returned nil")
)

// RunGame запускает одну игру с независимыми генераторами игры и стратегии
func RunGame(config campaign.Config, gameSeed, strategySeed uint64, newStrategy StrategyFactory) (Result, error) {
	if newStrategy.Create == nil {
		return Result{}, ErrNilStrategyFactory
	}

	strategy := newStrategy.Create(strategySeed)
	if strategy == nil {
		return Result{}, ErrNilStrategy
	}

	return runGame(config, gameSeed, strategy)
}

func runGame(config campaign.Config, gameSeed uint64, strategy Strategy) (Result, error) {
	currentGame, err := game.NewGame(config, gameSeed)
	if err != nil {
		return Result{}, fmt.Errorf("create game: %w", err)
	}

	state := currentGame.State()
	for !state.IsFinished() {
		direction, chooseErr := strategy.ChooseMove(state.Board())
		if chooseErr != nil {
			return Result{}, fmt.Errorf("choose move: %w", chooseErr)
		}

		if moveErr := currentGame.Move(direction); moveErr != nil {
			return Result{}, fmt.Errorf("make move: %w", moveErr)
		}

		state = currentGame.State()
	}

	maxCashback := state.Board().MaxLevel()
	reward, err := config.RewardFor(maxCashback)
	if err != nil {
		return Result{}, fmt.Errorf("determine reward: %w", err)
	}

	return Result{
		MaxCashback: maxCashback,
		Reward:      reward,
		Score:       state.Score(),
	}, nil
}

// Run запускает заданное число игр и собирает агрегированный отчёт
func Run(config campaign.Config, players int, seed uint64, newStrategy StrategyFactory) (Report, error) {
	if players <= 0 {
		return Report{}, ErrInvalidPlayers
	}
	if newStrategy.Create == nil {
		return Report{}, ErrNilStrategyFactory
	}
	strategyName := strings.TrimSpace(newStrategy.Name)
	if strategyName == "" {
		return Report{}, ErrInvalidStrategyName
	}

	report := Report{
		Players:                 players,
		BoardSize:               config.BoardSize,
		MovesLimit:              config.MovesLimit,
		Seed:                    seed,
		StrategyName:            strategyName,
		MaxRewardAllowedRate:    config.MaxRewardAllowedRate,
		MaxCashbackDistribution: make(map[cashback.Level]int),
		RewardDistribution:      make(map[string]int),
	}
	seedGenerator := rand.New(rand.NewPCG(seed, 0))

	for player := range players {
		gameSeed := seedGenerator.Uint64()
		strategySeed := seedGenerator.Uint64()
		strategy := newStrategy.Create(strategySeed)
		if strategy == nil {
			return Report{}, fmt.Errorf("player %d: %w", player+1, ErrNilStrategy)
		}

		result, err := runGame(config, gameSeed, strategy)
		if err != nil {
			return Report{}, fmt.Errorf("player %d: %w", player+1, err)
		}

		report.MaxCashbackDistribution[result.MaxCashback]++
		report.RewardDistribution[result.Reward.Name]++
		report.TotalScore += result.Score
		report.MaxScore = max(report.MaxScore, result.Score)
		if result.MaxCashback.Value() >= config.MaxRewardCashback.Value() {
			report.MaxRewardPlayers++
		}
	}

	report.Status = rewardRateStatus(report.MaxRewardPlayers, players, config.MaxRewardAllowedRate)

	return report, nil
}

func rewardRateStatus(maxRewardPlayers, players int, allowed campaign.Probability) ReportStatus {
	// Оба значения формируются из проверенного положительного числа игроков
	actualScaled := uint64(maxRewardPlayers) * uint64(campaign.ProbabilityScale) //nolint:gosec
	allowedScaled := uint64(players) * uint64(allowed.Units())                   //nolint:gosec
	if actualScaled <= allowedScaled {
		return StatusOK
	}
	return StatusFailed
}
