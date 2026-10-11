package game

import "testing"

func TestBoardHasValidMoves(t *testing.T) {
	t.Parallel()

	const overflowingLevel uint32 = 1 << 31
	tests := []struct {
		name  string
		board [][]uint32
		want  bool
	}{
		{
			name: "полностью пустое поле",
			board: [][]uint32{
				{0, 0},
				{0, 0},
			},
			want: false,
		},
		{
			name: "одна плитка и свободные клетки",
			board: [][]uint32{
				{1, 0},
				{0, 0},
			},
			want: true,
		},
		{
			name: "заполненное поле без равных соседей",
			board: [][]uint32{
				{1, 2},
				{4, 8},
			},
			want: false,
		},
		{
			name: "равные соседи по горизонтали",
			board: [][]uint32{
				{1, 1},
				{2, 4},
			},
			want: true,
		},
		{
			name: "равные соседи по вертикали",
			board: [][]uint32{
				{1, 2},
				{1, 4},
			},
			want: true,
		},
		{
			name: "равные плитки только по диагонали",
			board: [][]uint32{
				{1, 2},
				{4, 1},
			},
			want: false,
		},
		{
			name: "слияние привело бы к переполнению",
			board: [][]uint32{
				{overflowingLevel, overflowingLevel},
				{1, 2},
			},
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			board := boardFromValues(t, test.board)
			if got := board.HasValidMoves(); got != test.want {
				t.Errorf("HasValidMoves() = %t, ожидалось %t", got, test.want)
			}
		})
	}
}
