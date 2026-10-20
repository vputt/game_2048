package game

import (
	"cashbackmerge/internal/campaign"
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestNewGame(t *testing.T) {
	config := newGameTestConfig(t)
	currentGame, err := NewGame(config, 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}
	state := currentGame.State()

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
		t.Error("новая игра не должна быть завершена")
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

func TestNewGameUsesConfiguredBoardSize(t *testing.T) {
	for _, boardSize := range []int{4, 5} {
		t.Run(fmt.Sprintf("%dx%d", boardSize, boardSize), func(t *testing.T) {
			config := newGameTestConfigWithBoardSize(t, boardSize)
			currentGame, err := NewGame(config, 42)
			if err != nil {
				t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
			}

			board := currentGame.State().Board()
			if board.Size() != boardSize {
				t.Errorf("размер поля = %d, ожидалось %d", board.Size(), boardSize)
			}
			if got := len(board.EmptyPositions()); got != boardSize*boardSize-2 {
				t.Errorf("число пустых клеток = %d, ожидалось %d", got, boardSize*boardSize-2)
			}
		})
	}
}

func TestNewGameIsDeterministic(t *testing.T) {
	config := newGameTestConfig(t)
	first, err := NewGame(config, 12345)
	if err != nil {
		t.Fatalf("первый NewGame() вернул неожиданную ошибку: %v", err)
	}
	second, err := NewGame(config, 12345)
	if err != nil {
		t.Fatalf("второй NewGame() вернул неожиданную ошибку: %v", err)
	}

	firstBoard := first.State().Board()
	secondBoard := second.State().Board()
	if firstBoard.Size() != secondBoard.Size() || !slices.Equal(firstBoard.cells, secondBoard.cells) {
		t.Error("одинаковые config и seed создали разные поля")
	}
}

func TestGameStateReturnsIndependentSnapshot(t *testing.T) {
	currentGame, err := NewGame(newGameTestConfig(t), 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}

	snapshot := currentGame.State()
	snapshot.board.cells[0] = newTestLevel(t, 8)

	current := currentGame.State()
	if current.board.cells[0].Value() == 8 {
		t.Error("изменение снимка State изменило состояние активной игры")
	}
}

func TestNewGameCopiesSpawnRules(t *testing.T) {
	config := newGameTestConfig(t)
	currentGame, err := NewGame(config, 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}

	config.SpawnRules[0].Cashback = newTestLevel(t, 2)
	if got := currentGame.spawnRules[0].Cashback.Value(); got != 1 {
		t.Errorf("изменение Config изменило spawn-правила Game: получено %d, ожидалось 1", got)
	}
}

func TestGameMoveUpdatesStateAndSpawnsOneTile(t *testing.T) {
	currentGame, err := NewGame(newGameTestConfig(t), 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}
	currentGame.state.board = boardFromValues(t, [][]uint32{
		{1, 1, 0, 0},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
	})

	if err = currentGame.Move(Left); err != nil {
		t.Fatalf("Move() вернул неожиданную ошибку: %v", err)
	}

	state := currentGame.State()
	if state.MovesUsed() != 1 {
		t.Errorf("MovesUsed() = %d, ожидалось 1", state.MovesUsed())
	}
	if state.Score() != 2 {
		t.Errorf("Score() = %d, ожидалось 2", state.Score())
	}
	if got := len(state.Board().EmptyPositions()); got != DefaultBoardSize*DefaultBoardSize-2 {
		t.Errorf("число пустых клеток = %d, ожидалось %d", got, DefaultBoardSize*DefaultBoardSize-2)
	}
}

func TestGameMoveRejectsUnchangedBoard(t *testing.T) {
	currentGame, err := NewGame(newGameTestConfig(t), 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}
	currentGame.state.board = boardFromValues(t, [][]uint32{
		{1, 2, 0, 0},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
	})
	want := currentGame.State()

	err = currentGame.Move(Left)
	if !errors.Is(err, ErrInvalidMove) {
		t.Fatalf("Move() вернул ошибку %v, ожидалась %v", err, ErrInvalidMove)
	}

	got := currentGame.State()
	if !slices.Equal(got.board.cells, want.board.cells) || got.movesUsed != want.movesUsed || got.score != want.score {
		t.Error("невалидный ход изменил состояние игры")
	}
}

func TestGameMoveFinishesGameWithoutValidMoves(t *testing.T) {
	currentGame, err := NewGame(newGameTestConfig(t), 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}
	currentGame.state.board = boardFromValues(t, [][]uint32{
		{1, 1, 4, 8},
		{4, 8, 2, 4},
		{8, 2, 4, 8},
		{2, 4, 8, 2},
	})

	if err = currentGame.Move(Left); err != nil {
		t.Fatalf("Move() вернул неожиданную ошибку: %v", err)
	}
	if !currentGame.State().IsFinished() {
		t.Error("игра без доступных ходов не была завершена")
	}
	if err = currentGame.Move(Right); !errors.Is(err, ErrGameFinished) {
		t.Fatalf("ход после завершения вернул ошибку %v, ожидалась %v", err, ErrGameFinished)
	}
}

func TestGameMoveFinishesGameAtMovesLimit(t *testing.T) {
	config := newGameTestConfig(t)
	config.MovesLimit = 1
	currentGame, err := NewGame(config, 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}
	currentGame.state.board = boardFromValues(t, [][]uint32{
		{1, 0, 0, 0},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
	})

	if err = currentGame.Move(Right); err != nil {
		t.Fatalf("Move() вернул неожиданную ошибку: %v", err)
	}
	if !currentGame.State().IsFinished() {
		t.Error("игра не была завершена после исчерпания лимита ходов")
	}
}

func TestGameMoveDoesNotFinishGameAtMaxRewardCashback(t *testing.T) {
	currentGame, err := NewGame(newMaxRewardGameTestConfig(t), 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}
	currentGame.state.board = boardFromValues(t, [][]uint32{
		{16, 16, 0, 0},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
	})

	if err = currentGame.Move(Left); err != nil {
		t.Fatalf("Move() вернул неожиданную ошибку: %v", err)
	}

	state := currentGame.State()
	if got := state.Board().MaxLevel().Value(); got != 32 {
		t.Errorf("MaxLevel() = %d, ожидалось 32", got)
	}
	if state.IsFinished() {
		t.Error("достижение максимального уровня награды не должно завершать игру")
	}
}

func TestGameMoveRejectsInvalidDirectionWithoutChangingState(t *testing.T) {
	currentGame, err := NewGame(newGameTestConfig(t), 42)
	if err != nil {
		t.Fatalf("NewGame() вернул неожиданную ошибку: %v", err)
	}
	want := currentGame.State()

	err = currentGame.Move(Direction(100))
	if !errors.Is(err, ErrInvalidDirection) {
		t.Fatalf("Move() вернул ошибку %v, ожидалась %v", err, ErrInvalidDirection)
	}

	got := currentGame.State()
	if !slices.Equal(got.board.cells, want.board.cells) ||
		got.movesUsed != want.movesUsed ||
		got.score != want.score ||
		got.finished != want.finished {
		t.Error("неверное направление изменило состояние игры")
	}
}

func newGameTestConfig(t *testing.T) campaign.Config {
	return newGameTestConfigWithBoardSize(t, DefaultBoardSize)
}

func newGameTestConfigWithBoardSize(t *testing.T, boardSize int) campaign.Config {
	t.Helper()

	level := newTestLevel(t, 1)
	probability, err := campaign.NewProbability(1_000_000)
	if err != nil {
		t.Fatalf("NewProbability() вернул неожиданную ошибку: %v", err)
	}

	config, err := campaign.NewConfig(
		boardSize,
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

func newMaxRewardGameTestConfig(t *testing.T) campaign.Config {
	t.Helper()

	values := []uint32{1, 2, 4, 8, 16, 32}
	rewardNames := []string{"starter", "basic", "bronze", "silver", "gold", "maximum"}
	rewards := make([]campaign.Reward, len(values))
	for index, value := range values {
		rewards[index] = campaign.Reward{
			Cashback: newTestLevel(t, value),
			Name:     rewardNames[index],
		}
	}

	probability, err := campaign.NewProbability(1_000_000)
	if err != nil {
		t.Fatalf("NewProbability() вернул неожиданную ошибку: %v", err)
	}
	config, err := campaign.NewConfig(
		DefaultBoardSize,
		100,
		[]campaign.SpawnRule{{Cashback: rewards[0].Cashback, Probability: probability}},
		rewards[len(rewards)-1].Cashback,
		probability,
		rewards,
	)
	if err != nil {
		t.Fatalf("NewConfig() вернул неожиданную ошибку: %v", err)
	}
	return config
}
