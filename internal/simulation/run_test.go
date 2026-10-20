package simulation

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/cashback"
	"cashbackmerge/internal/game"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestRunGame(t *testing.T) {
	config := newSimulationConfig(t, 4, 4, campaign.ProbabilityScale)
	strategy := &countingStrategy{}
	const strategySeed uint64 = 99

	var receivedSeed uint64
	result, err := RunGame(config, 42, strategySeed, StrategyFactory{
		Name: "counting",
		Create: func(seed uint64) Strategy {
			receivedSeed = seed
			return strategy
		},
	})
	if err != nil {
		t.Fatalf("RunGame() вернул неожиданную ошибку: %v", err)
	}
	if receivedSeed != strategySeed {
		t.Errorf("фабрика получила seed %d, ожидалось %d", receivedSeed, strategySeed)
	}
	if strategy.moves != config.MovesLimit {
		t.Errorf("выполнено ходов: %d, ожидалось %d", strategy.moves, config.MovesLimit)
	}
	if result.MaxCashback.IsEmpty() {
		t.Error("RunGame() вернул пустой максимальный cashback")
	}
	wantReward, err := config.RewardFor(result.MaxCashback)
	if err != nil {
		t.Fatalf("RewardFor() вернул неожиданную ошибку: %v", err)
	}
	if result.Reward != wantReward {
		t.Errorf("Reward = %+v, ожидалось %+v", result.Reward, wantReward)
	}
}

func TestRunIsReproducibleAndCreatesIndependentStrategies(t *testing.T) {
	config := newSimulationConfig(t, 3, 4, campaign.ProbabilityScale)
	const players = 5
	const seed uint64 = 123

	firstSeeds := make([]uint64, 0, players)
	firstReport, err := Run(config, players, seed, recordingFactory(&firstSeeds))
	if err != nil {
		t.Fatalf("первый Run() вернул неожиданную ошибку: %v", err)
	}

	secondSeeds := make([]uint64, 0, players)
	secondReport, err := Run(config, players, seed, recordingFactory(&secondSeeds))
	if err != nil {
		t.Fatalf("второй Run() вернул неожиданную ошибку: %v", err)
	}

	if !reflect.DeepEqual(firstReport, secondReport) {
		t.Errorf("одинаковые входные данные дали разные отчёты")
	}
	if !reflect.DeepEqual(firstSeeds, secondSeeds) {
		t.Errorf("одинаковый общий seed дал разные strategySeed: %v и %v", firstSeeds, secondSeeds)
	}
	if len(firstSeeds) != players {
		t.Fatalf("создано стратегий: %d, ожидалось %d", len(firstSeeds), players)
	}

	uniqueSeeds := make(map[uint64]struct{}, players)
	for _, strategySeed := range firstSeeds {
		uniqueSeeds[strategySeed] = struct{}{}
	}
	if len(uniqueSeeds) != players {
		t.Errorf("не все игроки получили отдельный strategySeed: %v", firstSeeds)
	}
}

func TestRunAggregatesResultsAndChecksRewardRate(t *testing.T) {
	tests := []struct {
		name         string
		allowedUnits uint32
		wantStatus   ReportStatus
	}{
		{name: "OK", allowedUnits: campaign.ProbabilityScale, wantStatus: StatusOK},
		{name: "FAILED", allowedUnits: 0, wantStatus: StatusFailed},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := newSimulationConfig(t, 2, 1, test.allowedUnits)
			const players = 4

			report, err := Run(config, players, 77, recordingFactory(nil))
			if err != nil {
				t.Fatalf("Run() вернул неожиданную ошибку: %v", err)
			}

			if report.Players != players || report.MovesLimit != config.MovesLimit {
				t.Errorf("метаданные отчёта: Players=%d, MovesLimit=%d", report.Players, report.MovesLimit)
			}
			if report.BoardSize != config.BoardSize {
				t.Errorf("BoardSize = %d, ожидалось %d", report.BoardSize, config.BoardSize)
			}
			if report.StrategyName != "first-valid" {
				t.Errorf("StrategyName = %q, ожидалось %q", report.StrategyName, "first-valid")
			}
			if distributionTotal(report.MaxCashbackDistribution) != players {
				t.Errorf("распределение cashback не содержит результаты всех игроков")
			}
			if distributionTotal(report.RewardDistribution) != players {
				t.Errorf("распределение наград не содержит результаты всех игроков")
			}
			if report.MaxRewardPlayers != players {
				t.Errorf("максимальную награду получили %d из %d игроков", report.MaxRewardPlayers, players)
			}
			if report.TotalScore < report.MaxScore {
				t.Errorf("TotalScore %d меньше MaxScore %d", report.TotalScore, report.MaxScore)
			}
			if report.AverageScore() != float64(report.TotalScore)/float64(players) {
				t.Errorf("AverageScore() рассчитан неверно")
			}
			if report.Status != test.wantStatus {
				t.Errorf("Status = %q, ожидалось %q", report.Status, test.wantStatus)
			}
		})
	}
}

func TestRunRejectsInvalidArguments(t *testing.T) {
	config := newSimulationConfig(t, 1, 1, campaign.ProbabilityScale)
	validFactory := recordingFactory(nil)

	_, err := Run(config, 0, 1, validFactory)
	if !errors.Is(err, ErrInvalidPlayers) {
		t.Errorf("Run() с players=0 вернул ошибку %v, ожидалась %v", err, ErrInvalidPlayers)
	}

	_, err = Run(config, 1, 1, StrategyFactory{Name: "test"})
	if !errors.Is(err, ErrNilStrategyFactory) {
		t.Errorf("Run() без Create вернул ошибку %v, ожидалась %v", err, ErrNilStrategyFactory)
	}

	_, err = Run(config, 1, 1, StrategyFactory{Create: validFactory.Create})
	if !errors.Is(err, ErrInvalidStrategyName) {
		t.Errorf("Run() без имени вернул ошибку %v, ожидалась %v", err, ErrInvalidStrategyName)
	}

	_, err = Run(config, 1, 1, StrategyFactory{
		Name:   "nil",
		Create: func(uint64) Strategy { return nil },
	})
	if !errors.Is(err, ErrNilStrategy) {
		t.Errorf("Run() с nil-стратегией вернул ошибку %v, ожидалась %v", err, ErrNilStrategy)
	}
}

func TestRunWrapsStrategyError(t *testing.T) {
	config := newSimulationConfig(t, 1, 1, campaign.ProbabilityScale)
	strategyErr := errors.New("strategy failed")

	_, err := Run(config, 1, 1, StrategyFactory{
		Name: "error",
		Create: func(uint64) Strategy {
			return errorStrategy{err: strategyErr}
		},
	})
	if !errors.Is(err, strategyErr) {
		t.Fatalf("Run() вернул ошибку %v, ожидалась обёрнутая %v", err, strategyErr)
	}
	if !strings.Contains(err.Error(), "player 1: choose move") {
		t.Errorf("ошибка не содержит номер игрока и этап: %v", err)
	}
}

type countingStrategy struct {
	moves int
}

func (s *countingStrategy) ChooseMove(board game.Board) (game.Direction, error) {
	s.moves++
	return firstValidDirection(board)
}

type firstValidStrategy struct{}

func (firstValidStrategy) ChooseMove(board game.Board) (game.Direction, error) {
	return firstValidDirection(board)
}

func firstValidDirection(board game.Board) (game.Direction, error) {
	directions, err := board.ValidDirections()
	if err != nil {
		return 0, err
	}
	if len(directions) == 0 {
		return 0, errors.New("no valid directions")
	}
	return directions[0], nil
}

type errorStrategy struct {
	err error
}

func (s errorStrategy) ChooseMove(game.Board) (game.Direction, error) {
	return 0, s.err
}

func recordingFactory(seeds *[]uint64) StrategyFactory {
	return StrategyFactory{
		Name: "first-valid",
		Create: func(seed uint64) Strategy {
			if seeds != nil {
				*seeds = append(*seeds, seed)
			}
			return firstValidStrategy{}
		},
	}
}

func newSimulationConfig(t *testing.T, movesLimit int, maxReward, allowedUnits uint32) campaign.Config {
	t.Helper()

	rewards := make([]campaign.Reward, 0)
	for value := uint32(1); value <= maxReward; value *= 2 {
		rewards = append(rewards, campaign.Reward{
			Cashback: mustSimulationLevel(t, value),
			Name:     "reward-" + strconv.FormatUint(uint64(value), 10),
		})
	}

	config, err := campaign.NewConfig(
		game.DefaultBoardSize,
		movesLimit,
		[]campaign.SpawnRule{{
			Cashback:    mustSimulationLevel(t, 1),
			Probability: mustSimulationProbability(t, campaign.ProbabilityScale),
		}},
		mustSimulationLevel(t, maxReward),
		mustSimulationProbability(t, allowedUnits),
		rewards,
	)
	if err != nil {
		t.Fatalf("NewConfig() вернул неожиданную ошибку: %v", err)
	}
	return config
}

func mustSimulationLevel(t *testing.T, value uint32) cashback.Level {
	t.Helper()
	level, err := cashback.NewLevel(value)
	if err != nil {
		t.Fatalf("NewLevel(%d) вернул неожиданную ошибку: %v", value, err)
	}
	return level
}

func mustSimulationProbability(t *testing.T, units uint32) campaign.Probability {
	t.Helper()
	probability, err := campaign.NewProbability(units)
	if err != nil {
		t.Fatalf("NewProbability(%d) вернул неожиданную ошибку: %v", units, err)
	}
	return probability
}

func distributionTotal[K comparable](distribution map[K]int) int {
	total := 0
	for _, count := range distribution {
		total += count
	}
	return total
}
