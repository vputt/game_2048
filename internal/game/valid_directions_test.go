package game

import (
	"cashbackmerge/internal/cashback"
	"errors"
	"slices"
	"testing"
)

func TestBoardValidDirections(t *testing.T) {
	tests := []struct {
		name  string
		board [][]uint32
		want  []Direction
	}{
		{
			name: "доступны все направления",
			board: [][]uint32{
				{0, 0, 0},
				{0, 1, 0},
				{0, 0, 0},
			},
			want: []Direction{Up, Down, Left, Right},
		},
		{
			name: "доступны только горизонтальные направления",
			board: [][]uint32{
				{0, 1, 0},
				{0, 2, 0},
				{0, 4, 0},
			},
			want: []Direction{Left, Right},
		},
		{
			name: "доступны только вертикальные направления",
			board: [][]uint32{
				{0, 0, 0},
				{1, 2, 4},
				{0, 0, 0},
			},
			want: []Direction{Up, Down},
		},
		{
			name: "нет доступных направлений",
			board: [][]uint32{
				{1, 2},
				{4, 8},
			},
			want: []Direction{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			board := boardFromValues(t, test.board)
			original := board.Clone()

			got, err := board.ValidDirections()
			if err != nil {
				t.Fatalf("ValidDirections() вернул неожиданную ошибку: %v", err)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("ValidDirections() = %v, ожидалось %v", got, test.want)
			}
			if !equalRows(boardValues(board), boardValues(original)) {
				t.Errorf("ValidDirections() изменил исходное поле: получено %v, ожидалось %v", boardValues(board), test.board)
			}
		})
	}
}

func TestBoardValidDirectionsReturnsLevelOverflow(t *testing.T) {
	const overflowingLevel uint32 = 1 << 31
	board := boardFromValues(t, [][]uint32{
		{overflowingLevel, 1},
		{overflowingLevel, 2},
	})
	original := board.Clone()

	_, err := board.ValidDirections()
	if !errors.Is(err, cashback.ErrLevelOverflow) {
		t.Fatalf("ValidDirections() вернул ошибку %v, ожидалась %v", err, cashback.ErrLevelOverflow)
	}
	if !equalRows(boardValues(board), boardValues(original)) {
		t.Error("ValidDirections() изменил исходное поле при ошибке")
	}
}
