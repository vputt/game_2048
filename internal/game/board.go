// Package game содержит модель поля и состояние игровой сессии Cashback Merge
package game

import (
	"cashbackmerge/internal/cashback"
	"strconv"
	"strings"
)

const (
	// DefaultBoardSize определяет размер поля по умолчанию
	DefaultBoardSize = 4
	// MinBoardSize минимально допустимый размер поля
	MinBoardSize = 2
	// MaxBoardSize максимально допустимый размер поля
	MaxBoardSize = 64
)

// Board представляет игровое поле, состоящее из квадратной сетки клеток
type Board struct {
	size  int
	cells []cashback.Level
}

// NewBoard создаёт игровое поле указанного размера, если размер вне диапазона 2..64, возвращается ошибка
func NewBoard(size int) (Board, error) {
	if size < MinBoardSize || size > MaxBoardSize {
		return Board{}, ErrInvalidBoardSize
	}

	return Board{
		size:  size,
		cells: make([]cashback.Level, size*size),
	}, nil
}

// Size возвращает размер поля
func (b Board) Size() int {
	return b.size
}

// LevelAt возвращает уровень кэшбэка в указанной позиции поля,
// если координаты позиции вне поля, возвращается ошибка
func (b Board) LevelAt(position Position) (cashback.Level, error) {
	if position.Row < 0 || position.Row >= b.Size() || position.Column < 0 || position.Column >= b.Size() {
		return cashback.Level{}, ErrPositionOutOfBounds
	}

	level := b.cells[position.Row*b.size+position.Column]
	return level, nil
}

// Place пытается поставить плитку с указанным уровнем кэшбэка в указанную позицию поля,
// если клетка уже занята или уровень кэшбэка пустой, возвращается ошибка,
// в случае успеха возвращается новая копия поля с установленной плиткой
func (b Board) Place(position Position, level cashback.Level) (Board, error) {
	if level.IsEmpty() {
		return Board{}, cashback.ErrInvalidLevel
	}

	cell, err := b.LevelAt(position)
	if err != nil {
		return Board{}, err
	}

	if !cell.IsEmpty() {
		return Board{}, ErrCellOccupied
	}

	index := position.Row*b.size + position.Column
	newBoard := b.Clone()
	newBoard.cells[index] = level
	return newBoard, nil
}

// Clone возвращает глубокую копию Board, чтобы изменения в копии не влияли на исходное поле
func (b Board) Clone() Board {
	cells := make([]cashback.Level, len(b.cells))
	copy(cells, b.cells)
	return Board{
		size:  b.size,
		cells: cells,
	}
}

// MaxLevel возвращает максимальный уровень кэшбэка на поле
func (b Board) MaxLevel() cashback.Level {
	maxLevel := cashback.Level{}
	for _, level := range b.cells {
		if level.Value() > maxLevel.Value() {
			maxLevel = level
		}
	}
	return maxLevel
}

// EmptyPositions возвращает срез всех пустых позиций на поле
func (b Board) EmptyPositions() []Position {
	positions := make([]Position, 0, len(b.cells))

	index := 0
	for row := 0; row < b.size; row++ {
		for column := 0; column < b.size; column++ {
			if b.cells[index].IsEmpty() {
				positions = append(positions, Position{
					Row:    row,
					Column: column,
				})
			}
			index++
		}
	}

	return positions
}

// String возвращает текстовое представление поля по строкам
func (b Board) String() string {
	var builder strings.Builder

	for row := 0; row < b.size; row++ {
		if row > 0 {
			builder.WriteByte('\n')
		}

		for column := 0; column < b.size; column++ {
			if column > 0 {
				builder.WriteByte(' ')
			}

			level := b.cells[row*b.size+column]
			if level.IsEmpty() {
				builder.WriteByte('.')
				continue
			}
			builder.WriteString(strconv.FormatUint(uint64(level.Value()), 10))
		}
	}

	return builder.String()
}
