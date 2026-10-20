package strategy

import (
	"cashbackmerge/internal/cashback"
	"cashbackmerge/internal/game"
	"errors"
	"slices"
	"testing"
)

func TestRandomChooseMoveIsReproducibleAndReturnsValidDirection(t *testing.T) {
	board := newTestBoard(t, [][]uint32{
		{0, 1, 0},
		{0, 2, 0},
		{0, 4, 0},
	})
	validDirections, err := board.ValidDirections()
	if err != nil {
		t.Fatalf("ValidDirections() вернул неожиданную ошибку: %v", err)
	}

	first := NewRandom(42)
	second := NewRandom(42)
	for moveNumber := range 20 {
		firstDirection, firstErr := first.ChooseMove(board)
		if firstErr != nil {
			t.Fatalf("первый ChooseMove() на ходе %d вернул неожиданную ошибку: %v", moveNumber, firstErr)
		}
		secondDirection, secondErr := second.ChooseMove(board)
		if secondErr != nil {
			t.Fatalf("второй ChooseMove() на ходе %d вернул неожиданную ошибку: %v", moveNumber, secondErr)
		}

		if !slices.Contains(validDirections, firstDirection) {
			t.Errorf("ChooseMove() вернул недоступное направление %v; доступны %v", firstDirection, validDirections)
		}
		if firstDirection != secondDirection {
			t.Errorf("стратегии с одинаковым seed на ходе %d выбрали %v и %v", moveNumber, firstDirection, secondDirection)
		}
	}
}

func TestRandomChooseMoveWithSingleValidDirection(t *testing.T) {
	board := newTestBoard(t, [][]uint32{
		{1, 0},
		{2, 0},
	})

	for _, seed := range []uint64{0, 1, 42, ^uint64(0)} {
		random := NewRandom(seed)
		got, err := random.ChooseMove(board)
		if err != nil {
			t.Fatalf("ChooseMove() с seed %d вернул неожиданную ошибку: %v", seed, err)
		}
		if got != game.Right {
			t.Errorf("ChooseMove() с seed %d вернул %v, ожидалось %v", seed, got, game.Right)
		}
	}
}

func TestRandomChooseMoveWithoutValidDirections(t *testing.T) {
	board := newTestBoard(t, [][]uint32{
		{1, 2},
		{4, 8},
	})

	_, err := NewRandom(42).ChooseMove(board)
	if !errors.Is(err, ErrNoValidDirections) {
		t.Fatalf("ChooseMove() вернул ошибку %v, ожидалась %v", err, ErrNoValidDirections)
	}
}

func TestRandomChooseMovePropagatesBoardError(t *testing.T) {
	const overflowingLevel uint32 = 1 << 31
	board := newTestBoard(t, [][]uint32{
		{overflowingLevel, 1},
		{overflowingLevel, 2},
	})

	_, err := NewRandom(42).ChooseMove(board)
	if !errors.Is(err, cashback.ErrLevelOverflow) {
		t.Fatalf("ChooseMove() вернул ошибку %v, ожидалась %v", err, cashback.ErrLevelOverflow)
	}
}

func TestRandomName(t *testing.T) {
	if got := NewRandom(42).Name(); got != "random" {
		t.Errorf("Name() = %q, ожидалось %q", got, "random")
	}
}

func newTestBoard(t *testing.T, rows [][]uint32) game.Board {
	t.Helper()

	board, err := game.NewBoard(len(rows))
	if err != nil {
		t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", len(rows), err)
	}

	for row, values := range rows {
		if len(values) != len(rows) {
			t.Fatalf("строка %d имеет длину %d, ожидалось %d", row, len(values), len(rows))
		}
		for column, value := range values {
			if value == 0 {
				continue
			}

			level, levelErr := cashback.NewLevel(value)
			if levelErr != nil {
				t.Fatalf("NewLevel(%d) вернул неожиданную ошибку: %v", value, levelErr)
			}
			board, err = board.Place(game.Position{Row: row, Column: column}, level)
			if err != nil {
				t.Fatalf("Place(%d, %d) вернул неожиданную ошибку: %v", row, column, err)
			}
		}
	}

	return board
}
