package strategy

import (
	"cashbackmerge/internal/game"
	"errors"
	"reflect"
	"testing"
)

func TestGreedyScoreChoosesMaximumScore(t *testing.T) {
	board := newTestBoard(t, [][]uint32{
		{2, 2, 4, 4},
		{8, 16, 32, 64},
		{16, 32, 64, 128},
		{32, 64, 128, 256},
	})

	direction, err := NewGreedyScore().ChooseMove(board)
	if err != nil {
		t.Fatalf("ChooseMove() вернул неожиданную ошибку: %v", err)
	}
	if direction != game.Left {
		t.Errorf("ChooseMove() = %v, ожидалось %v", direction, game.Left)
	}
}

func TestGreedyScoreUsesEmptyCellsAsTieBreaker(t *testing.T) {
	board := newTestBoard(t, [][]uint32{
		{1, 1, 4, 8},
		{4, 8, 2, 16},
		{1, 1, 2, 32},
		{8, 16, 64, 128},
	})

	direction, err := NewGreedyScore().ChooseMove(board)
	if err != nil {
		t.Fatalf("ChooseMove() вернул неожиданную ошибку: %v", err)
	}
	if direction != game.Left {
		t.Errorf("ChooseMove() = %v, ожидалось %v", direction, game.Left)
	}
}

func TestGreedyScoreUsesStableDirectionOrderAndPreservesBoard(t *testing.T) {
	board := newTestBoard(t, [][]uint32{
		{0, 0, 0},
		{0, 1, 0},
		{0, 0, 0},
	})
	wantBoard := board.Clone()

	direction, err := NewGreedyScore().ChooseMove(board)
	if err != nil {
		t.Fatalf("ChooseMove() вернул неожиданную ошибку: %v", err)
	}
	if direction != game.Up {
		t.Errorf("ChooseMove() = %v, ожидалось %v", direction, game.Up)
	}
	if !reflect.DeepEqual(board, wantBoard) {
		t.Error("ChooseMove() изменил исходную доску")
	}
}

func TestGreedyScoreReturnsErrorWithoutValidDirections(t *testing.T) {
	board := newTestBoard(t, [][]uint32{
		{1, 2},
		{4, 8},
	})

	_, err := NewGreedyScore().ChooseMove(board)
	if !errors.Is(err, ErrNoValidDirections) {
		t.Fatalf("ChooseMove() вернул ошибку %v, ожидалась %v", err, ErrNoValidDirections)
	}
}
