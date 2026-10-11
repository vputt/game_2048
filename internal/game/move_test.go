package game

import (
	"cashbackmerge/internal/cashback"
	"errors"
	"slices"
	"testing"
)

func TestMergeLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		line      []uint32
		want      []uint32
		wantScore uint64
	}{
		{name: "пустая линия", line: []uint32{0, 0, 0, 0}, want: []uint32{0, 0, 0, 0}},
		{name: "только сдвиг", line: []uint32{0, 2, 0, 4}, want: []uint32{2, 4, 0, 0}},
		{name: "одно слияние", line: []uint32{1, 1, 0, 0}, want: []uint32{2, 0, 0, 0}, wantScore: 2},
		{name: "слияние через пустые клетки", line: []uint32{1, 0, 1, 0}, want: []uint32{2, 0, 0, 0}, wantScore: 2},
		{name: "три одинаковые плитки", line: []uint32{1, 1, 1, 0}, want: []uint32{2, 1, 0, 0}, wantScore: 2},
		{name: "запрет повторного слияния", line: []uint32{1, 1, 2, 0}, want: []uint32{2, 2, 0, 0}, wantScore: 2},
		{name: "две независимые пары", line: []uint32{2, 2, 4, 4}, want: []uint32{4, 8, 0, 0}, wantScore: 12},
		{name: "произвольная длина", line: []uint32{1, 1, 2, 2, 2}, want: []uint32{2, 4, 2, 0, 0}, wantScore: 6},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			line := levelsFromValues(t, test.line)
			original := slices.Clone(line)

			merged, score, err := mergeLine(line)
			if err != nil {
				t.Fatalf("mergeLine() вернул неожиданную ошибку: %v", err)
			}
			if got := valuesFromLevels(merged); !slices.Equal(got, test.want) {
				t.Errorf("mergeLine() = %v, ожидалось %v", got, test.want)
			}
			if score != test.wantScore {
				t.Errorf("scoreDelta = %d, ожидалось %d", score, test.wantScore)
			}
			if !slices.Equal(line, original) {
				t.Errorf("mergeLine() изменил исходную линию: получено %v, было %v", valuesFromLevels(line), test.line)
			}
		})
	}
}

func TestMergeLineReturnsLevelOverflow(t *testing.T) {
	t.Parallel()

	const overflowingLevel uint32 = 1 << 31
	line := levelsFromValues(t, []uint32{overflowingLevel, overflowingLevel})

	_, _, err := mergeLine(line)
	if !errors.Is(err, cashback.ErrLevelOverflow) {
		t.Fatalf("mergeLine() вернул ошибку %v, ожидалась %v", err, cashback.ErrLevelOverflow)
	}
}

func TestBoardShift(t *testing.T) {
	t.Parallel()

	initial := [][]uint32{
		{1, 0, 1},
		{1, 2, 0},
		{2, 2, 2},
	}
	tests := []struct {
		name      string
		direction Direction
		want      [][]uint32
	}{
		{
			name:      "влево",
			direction: Left,
			want: [][]uint32{
				{2, 0, 0},
				{1, 2, 0},
				{4, 2, 0},
			},
		},
		{
			name:      "вправо",
			direction: Right,
			want: [][]uint32{
				{0, 0, 2},
				{0, 1, 2},
				{0, 2, 4},
			},
		},
		{
			name:      "вверх",
			direction: Up,
			want: [][]uint32{
				{2, 4, 1},
				{2, 0, 2},
				{0, 0, 0},
			},
		},
		{
			name:      "вниз",
			direction: Down,
			want: [][]uint32{
				{0, 0, 0},
				{2, 0, 1},
				{2, 4, 2},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			board := boardFromValues(t, initial)
			original := board.Clone()

			shifted, score, changed, err := board.Shift(test.direction)
			if err != nil {
				t.Fatalf("Shift() вернул неожиданную ошибку: %v", err)
			}
			if !changed {
				t.Error("Shift() сообщил, что поле не изменилось")
			}
			if score != 6 {
				t.Errorf("scoreDelta = %d, ожидалось 6", score)
			}
			if got := boardValues(shifted); !equalRows(got, test.want) {
				t.Errorf("Shift() вернул поле %v, ожидалось %v", got, test.want)
			}
			if got := boardValues(board); !equalRows(got, boardValues(original)) {
				t.Errorf("Shift() изменил исходное поле: получено %v, ожидалось %v", got, initial)
			}
		})
	}
}

func TestBoardShiftWithoutChanges(t *testing.T) {
	t.Parallel()

	board := boardFromValues(t, [][]uint32{
		{1, 2},
		{4, 8},
	})

	shifted, score, changed, err := board.Shift(Left)
	if err != nil {
		t.Fatalf("Shift() вернул неожиданную ошибку: %v", err)
	}
	if changed {
		t.Error("Shift() сообщил об изменении неподвижного поля")
	}
	if score != 0 {
		t.Errorf("scoreDelta = %d, ожидалось 0", score)
	}
	if !equalRows(boardValues(shifted), boardValues(board)) {
		t.Error("Shift() изменил неподвижное поле")
	}
}

func TestBoardShiftRejectsInvalidDirection(t *testing.T) {
	t.Parallel()

	board := boardFromValues(t, [][]uint32{
		{1, 0},
		{0, 0},
	})

	_, _, _, err := board.Shift(Direction(100))
	if !errors.Is(err, ErrInvalidDirection) {
		t.Fatalf("Shift() вернул ошибку %v, ожидалась %v", err, ErrInvalidDirection)
	}
}

func TestBoardShiftReturnsLevelOverflow(t *testing.T) {
	t.Parallel()

	const overflowingLevel uint32 = 1 << 31
	board := boardFromValues(t, [][]uint32{
		{overflowingLevel, overflowingLevel},
		{0, 0},
	})
	original := board.Clone()

	_, _, _, err := board.Shift(Left)
	if !errors.Is(err, cashback.ErrLevelOverflow) {
		t.Fatalf("Shift() вернул ошибку %v, ожидалась %v", err, cashback.ErrLevelOverflow)
	}
	if !equalRows(boardValues(board), boardValues(original)) {
		t.Error("Shift() изменил исходное поле при ошибке")
	}
}

func levelsFromValues(t *testing.T, values []uint32) []cashback.Level {
	t.Helper()

	levels := make([]cashback.Level, len(values))
	for index, value := range values {
		if value == 0 {
			continue
		}

		level, err := cashback.NewLevel(value)
		if err != nil {
			t.Fatalf("cashback.NewLevel(%d) вернул неожиданную ошибку: %v", value, err)
		}
		levels[index] = level
	}
	return levels
}

func valuesFromLevels(levels []cashback.Level) []uint32 {
	values := make([]uint32, len(levels))
	for index, level := range levels {
		values[index] = level.Value()
	}
	return values
}

func boardFromValues(t *testing.T, rows [][]uint32) Board {
	t.Helper()

	board, err := NewBoard(len(rows))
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
			level := levelsFromValues(t, []uint32{value})[0]
			board, err = board.Place(Position{Row: row, Column: column}, level)
			if err != nil {
				t.Fatalf("Place(%d, %d) вернул неожиданную ошибку: %v", row, column, err)
			}
		}
	}
	return board
}

func boardValues(board Board) [][]uint32 {
	rows := make([][]uint32, board.Size())
	for row := range board.Size() {
		rows[row] = make([]uint32, board.Size())
		for column := range board.Size() {
			rows[row][column] = board.cells[row*board.size+column].Value()
		}
	}
	return rows
}

func equalRows(left, right [][]uint32) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if !slices.Equal(left[index], right[index]) {
			return false
		}
	}
	return true
}
