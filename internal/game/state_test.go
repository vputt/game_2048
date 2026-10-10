package game

import (
	"cashbackmerge/internal/campaign"
	"slices"
	"testing"
)

func TestNewInitialState(t *testing.T) {
	config := newInitialStateTestConfig(t)

	state, err := NewInitialState(config, 42)
	if err != nil {
		t.Fatalf("NewInitialState() вернул неожиданную ошибку: %v", err)
	}

	if state.Board().Size() != DefaultBoardSize {
		t.Errorf("размер поля = %d, ожидалось %d", state.Board().Size(), DefaultBoardSize)
	}
	if got := len(state.Board().EmptyPositions()); got != DefaultBoardSize*DefaultBoardSize-2 {
		t.Errorf("число пустых клеток = %d, ожидалось %d", got, DefaultBoardSize*DefaultBoardSize-2)
	}
	if state.MovesLimit() != config.MovesLimit {
		t.Errorf("MovesLimit() = %d, ожидалось %d", state.MovesLimit(), config.MovesLimit)
	}
	if state.MovesUsed() != 0 {
		t.Errorf("MovesUsed() = %d, ожидалось 0", state.MovesUsed())
	}
	if state.Score() != 0 {
		t.Errorf("Score() = %d, ожидалось 0", state.Score())
	}
	if state.IsFinished() {
		t.Error("новое состояние не должно быть завершено")
	}

	for row := range DefaultBoardSize {
		for column := range DefaultBoardSize {
			level, levelErr := state.Board().LevelAt(Position{Row: row, Column: column})
			if levelErr != nil {
				t.Fatalf("LevelAt() вернул неожиданную ошибку: %v", levelErr)
			}
			if !level.IsEmpty() && level.Value() != 1 {
				t.Errorf("начальная плитка имеет уровень %d, ожидался 1", level.Value())
			}
		}
	}
}

func TestNewInitialStateIsDeterministic(t *testing.T) {
	config := newInitialStateTestConfig(t)

	first, err := NewInitialState(config, 12345)
	if err != nil {
		t.Fatalf("первый NewInitialState() вернул неожиданную ошибку: %v", err)
	}
	second, err := NewInitialState(config, 12345)
	if err != nil {
		t.Fatalf("второй NewInitialState() вернул неожиданную ошибку: %v", err)
	}

	firstBoard := first.Board()
	secondBoard := second.Board()
	if firstBoard.Size() != secondBoard.Size() || !slices.Equal(firstBoard.cells, secondBoard.cells) {
		t.Error("одинаковый seed создал разные поля")
	}
}

func newInitialStateTestConfig(t *testing.T) campaign.Config {
	t.Helper()

	level := newTestLevel(t, 1)
	probability, err := campaign.NewProbability(1_000_000)
	if err != nil {
		t.Fatalf("NewProbability() вернул неожиданную ошибку: %v", err)
	}

	config, err := campaign.NewConfig(
		100,
		[]campaign.SpawnRule{{Cashback: level, Probability: probability}},
		level,
		probability,
		[]campaign.Reward{{Cashback: level, Name: "starter"}},
	)
	if err != nil {
		t.Fatalf("NewConfig() вернул неожиданную ошибку: %v", err)
	}
	return config
}
