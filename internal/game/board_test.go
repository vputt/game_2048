package game

import (
	"cashbackmerge/internal/cashback"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestSizesBoard(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantErr bool
	}{
		{name: "допустимый размер 2", size: 2, wantErr: false},
		{name: "допустимый размер 4", size: 4, wantErr: false},
		{name: "допустимый размер 5", size: 5, wantErr: false},
		{name: "допустимый размер 64", size: 64, wantErr: false},
		{name: "недопустимый размер -1", size: -1, wantErr: true},
		{name: "недопустимый размер 0", size: 0, wantErr: true},
		{name: "недопустимый размер 1", size: 1, wantErr: true},
		{name: "недопустимый размер 65", size: 65, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := NewBoard(tt.size)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidBoardSize) {
					t.Fatalf("NewBoard(%d): получена ошибка %v, ожидалась %v", tt.size, err, ErrInvalidBoardSize)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", tt.size, err)
			}

			if b.Size() != tt.size {
				t.Errorf("NewBoard(%d) вернул поле размера %d, ожидался размер %d", tt.size, b.Size(), tt.size)
			}

			if len(b.EmptyPositions()) != tt.size*tt.size {
				t.Errorf("NewBoard(%d) вернул поле с %d пустыми позициями, ожидалось %d", tt.size, len(b.EmptyPositions()), tt.size*tt.size)
			}
		})
	}
}

func TestLevelAt(t *testing.T) {
	tests := []struct {
		name      string
		size      int
		positions []Position
	}{
		{
			name: "поле 3x3: углы и центр",
			size: 3,
			positions: []Position{
				{Row: 0, Column: 0},
				{Row: 0, Column: 2},
				{Row: 2, Column: 0},
				{Row: 2, Column: 2},
				{Row: 1, Column: 1},
			},
		},
		{
			name: "поле 5x5: углы и внутренние позиции",
			size: 5,
			positions: []Position{
				{Row: 0, Column: 0},
				{Row: 0, Column: 4},
				{Row: 4, Column: 0},
				{Row: 4, Column: 4},
				{Row: 1, Column: 3},
				{Row: 3, Column: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board, err := NewBoard(tt.size)
			if err != nil {
				t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", tt.size, err)
			}

			for i, position := range tt.positions {
				want := newTestLevel(t, uint32(1)<<i)
				board, err = board.Place(position, want)
				if err != nil {
					t.Fatalf("Place(%+v) вернул неожиданную ошибку: %v", position, err)
				}

				got, err := board.LevelAt(position)
				if err != nil {
					t.Fatalf("LevelAt(%+v) вернул неожиданную ошибку: %v", position, err)
				}
				if got != want {
					t.Errorf("LevelAt(%+v) вернул %d, ожидалось %d", position, got.Value(), want.Value())
				}
			}
		})
	}
}

func TestLevelAtOutOfBounds(t *testing.T) {
	board, err := NewBoard(DefaultBoardSize)
	if err != nil {
		t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", DefaultBoardSize, err)
	}

	tests := []Position{
		{Row: -1, Column: 0},
		{Row: 0, Column: -1},
		{Row: DefaultBoardSize, Column: 0},
		{Row: 0, Column: DefaultBoardSize},
		{Row: DefaultBoardSize + 1, Column: 2},
		{Row: 2, Column: DefaultBoardSize + 1},
	}

	for _, position := range tests {
		t.Run(positionName(position), func(t *testing.T) {
			_, err := board.LevelAt(position)
			if !errors.Is(err, ErrPositionOutOfBounds) {
				t.Errorf("LevelAt(%+v): получена ошибка %v, ожидалась %v", position, err, ErrPositionOutOfBounds)
			}
		})
	}
}

func TestPlaceReturnsNewBoard(t *testing.T) {
	board, err := NewBoard(DefaultBoardSize)
	if err != nil {
		t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", DefaultBoardSize, err)
	}

	position := Position{Row: 1, Column: 2}
	want := newTestLevel(t, 2)
	placed, err := board.Place(position, want)
	if err != nil {
		t.Fatalf("Place(%+v) вернул неожиданную ошибку: %v", position, err)
	}

	originalLevel, err := board.LevelAt(position)
	if err != nil {
		t.Fatalf("LevelAt(%+v) для исходного поля вернул неожиданную ошибку: %v", position, err)
	}
	if !originalLevel.IsEmpty() {
		t.Errorf("Place изменил исходное поле: получен уровень %d, ожидалась пустая клетка", originalLevel.Value())
	}

	placedLevel, err := placed.LevelAt(position)
	if err != nil {
		t.Fatalf("LevelAt(%+v) для нового поля вернул неожиданную ошибку: %v", position, err)
	}
	if placedLevel != want {
		t.Errorf("в размещённой плитке получен уровень %d, ожидался %d", placedLevel.Value(), want.Value())
	}
}

func TestPlaceRejectsOccupiedCellWithoutMutation(t *testing.T) {
	board, err := NewBoard(DefaultBoardSize)
	if err != nil {
		t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", DefaultBoardSize, err)
	}

	position := Position{Row: 2, Column: 1}
	firstLevel := newTestLevel(t, 2)
	secondLevel := newTestLevel(t, 4)
	placed, err := board.Place(position, firstLevel)
	if err != nil {
		t.Fatalf("первый Place(%+v) вернул неожиданную ошибку: %v", position, err)
	}

	_, err = placed.Place(position, secondLevel)
	if !errors.Is(err, ErrCellOccupied) {
		t.Fatalf("второй Place(%+v): получена ошибка %v, ожидалась %v", position, err, ErrCellOccupied)
	}

	originalLevel, err := board.LevelAt(position)
	if err != nil {
		t.Fatalf("LevelAt(%+v) для исходного поля вернул неожиданную ошибку: %v", position, err)
	}
	if !originalLevel.IsEmpty() {
		t.Errorf("неуспешный Place изменил исходное поле: получен уровень %d, ожидалась пустая клетка", originalLevel.Value())
	}

	placedLevel, err := placed.LevelAt(position)
	if err != nil {
		t.Fatalf("LevelAt(%+v) для предыдущей версии поля вернул неожиданную ошибку: %v", position, err)
	}
	if placedLevel != firstLevel {
		t.Errorf("неуспешный Place изменил предыдущую версию поля: получен уровень %d, ожидался %d", placedLevel.Value(), firstLevel.Value())
	}
}

func TestPlaceRejectsEmptyLevel(t *testing.T) {
	board, err := NewBoard(DefaultBoardSize)
	if err != nil {
		t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", DefaultBoardSize, err)
	}

	position := Position{Row: 0, Column: 0}
	_, err = board.Place(position, cashback.Level{})
	if !errors.Is(err, cashback.ErrInvalidLevel) {
		t.Fatalf("Place с пустым уровнем: получена ошибка %v, ожидалась %v", err, cashback.ErrInvalidLevel)
	}

	level, err := board.LevelAt(position)
	if err != nil {
		t.Fatalf("LevelAt(%+v) вернул неожиданную ошибку: %v", position, err)
	}
	if !level.IsEmpty() {
		t.Errorf("неуспешный Place изменил поле: получен уровень %d, ожидалась пустая клетка", level.Value())
	}
}

func TestEmptyPositionsRowMajorOrder(t *testing.T) {
	board, err := NewBoard(3)
	if err != nil {
		t.Fatalf("NewBoard(3) вернул неожиданную ошибку: %v", err)
	}

	occupied := []Position{
		{Row: 0, Column: 1},
		{Row: 1, Column: 1},
		{Row: 2, Column: 0},
	}
	level := newTestLevel(t, 1)
	for _, position := range occupied {
		board, err = board.Place(position, level)
		if err != nil {
			t.Fatalf("Place(%+v) вернул неожиданную ошибку: %v", position, err)
		}
	}

	want := []Position{
		{Row: 0, Column: 0},
		{Row: 0, Column: 2},
		{Row: 1, Column: 0},
		{Row: 1, Column: 2},
		{Row: 2, Column: 1},
		{Row: 2, Column: 2},
	}
	got := board.EmptyPositions()

	if !reflect.DeepEqual(got, want) {
		t.Errorf("EmptyPositions() вернул %+v, ожидалось %+v", got, want)
	}
}

func TestMaxLevel(t *testing.T) {
	board, err := NewBoard(DefaultBoardSize)
	if err != nil {
		t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", DefaultBoardSize, err)
	}

	if got := board.MaxLevel(); !got.IsEmpty() {
		t.Errorf("MaxLevel() для пустого поля вернул %d, ожидался пустой уровень", got.Value())
	}

	tiles := []struct {
		position Position
		value    uint32
	}{
		{position: Position{Row: 0, Column: 0}, value: 2},
		{position: Position{Row: 1, Column: 2}, value: 16},
		{position: Position{Row: 3, Column: 3}, value: 4},
	}
	for _, tile := range tiles {
		board, err = board.Place(tile.position, newTestLevel(t, tile.value))
		if err != nil {
			t.Fatalf("Place(%+v) вернул неожиданную ошибку: %v", tile.position, err)
		}
	}

	if got := board.MaxLevel().Value(); got != 16 {
		t.Errorf("MaxLevel() вернул %d, ожидалось 16", got)
	}
}

func TestCloneDeepCopiesCells(t *testing.T) {
	board, err := NewBoard(DefaultBoardSize)
	if err != nil {
		t.Fatalf("NewBoard(%d) вернул неожиданную ошибку: %v", DefaultBoardSize, err)
	}

	originalLevel := newTestLevel(t, 2)
	position := Position{Row: 0, Column: 0}
	board, err = board.Place(position, originalLevel)
	if err != nil {
		t.Fatalf("Place(%+v) вернул неожиданную ошибку: %v", position, err)
	}

	clone := board.Clone()
	clone.cells[0] = newTestLevel(t, 8)

	got, err := board.LevelAt(position)
	if err != nil {
		t.Fatalf("LevelAt(%+v) вернул неожиданную ошибку: %v", position, err)
	}
	if got != originalLevel {
		t.Errorf("изменение клона изменило уровень исходного поля на %d, ожидался %d", got.Value(), originalLevel.Value())
	}
}

func TestBoardString(t *testing.T) {
	board, err := NewBoard(2)
	if err != nil {
		t.Fatalf("NewBoard(2) вернул неожиданную ошибку: %v", err)
	}

	board, err = board.Place(Position{Row: 0, Column: 0}, newTestLevel(t, 1))
	if err != nil {
		t.Fatalf("Place() вернул неожиданную ошибку: %v", err)
	}
	board, err = board.Place(Position{Row: 1, Column: 1}, newTestLevel(t, 16))
	if err != nil {
		t.Fatalf("Place() вернул неожиданную ошибку: %v", err)
	}

	const want = "1 .\n. 16"
	if got := board.String(); got != want {
		t.Errorf("Board.String() = %q, ожидалось %q", got, want)
	}
}

func newTestLevel(t *testing.T, value uint32) cashback.Level {
	t.Helper()

	level, err := cashback.NewLevel(value)
	if err != nil {
		t.Fatalf("cashback.NewLevel(%d) вернул неожиданную ошибку: %v", value, err)
	}

	return level
}

func positionName(position Position) string {
	return fmt.Sprintf("строка=%d/столбец=%d", position.Row, position.Column)
}
