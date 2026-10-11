package game

import (
	"cashbackmerge/internal/cashback"
	"fmt"
)

// Shift возвращает новое поле после сдвига и слияния плиток в указанном направлении
// scoreDelta содержит сумму уровней, созданных слияниями, changed - отличается ли новое поле от исходного
func (b Board) Shift(direction Direction) (next Board, scoreDelta uint64, changed bool, err error) {
	if direction > Right {
		return Board{}, 0, false, ErrInvalidDirection
	}

	next = b.Clone()
	line := make([]cashback.Level, b.Size())

	for lineIndex := 0; lineIndex < b.Size(); lineIndex++ {
		// читаем строку в ее логическом порядке(в зависимости от направления хода)
		for offset := 0; offset < b.Size(); offset++ {
			position := linePosition(direction, lineIndex, offset, b.Size())
			line[offset] = b.cells[position.Row*b.size+position.Column]
		}

		lineScore, mergeErr := mergeLine(line)
		if mergeErr != nil {
			return Board{}, 0, false, fmt.Errorf("merge line %d: %w", lineIndex, mergeErr)
		}
		scoreDelta += lineScore

		// собираем строку обратно в том направлении, в котором она была
		for offset, level := range line {
			position := linePosition(direction, lineIndex, offset, b.Size())
			index := position.Row*b.size + position.Column
			if level != b.cells[index] {
				changed = true
			}
			next.cells[index] = level
		}
	}

	return next, scoreDelta, changed, nil
}

func linePosition(direction Direction, lineIndex, offset, size int) Position {
	switch direction {
	case Up:
		return Position{Row: offset, Column: lineIndex}
	case Down:
		return Position{Row: size - 1 - offset, Column: lineIndex}
	case Left:
		return Position{Row: lineIndex, Column: offset}
	case Right:
		return Position{Row: lineIndex, Column: size - 1 - offset}
	default:
		panic("linePosition called with invalid direction")
	}
}

// mergeLine сдвигает непустые плитки к началу переданной рабочей линии
// и объединяет соседние равные уровни на месте,
// одна исходная плитка может участвовать не более чем в одном слиянии
func mergeLine(line []cashback.Level) (scoreDelta uint64, err error) {

	// перемещаем непустые пликти в начало
	nonEmptyCount := 0
	for _, level := range line {
		if level.IsEmpty() {
			continue
		}

		line[nonEmptyCount] = level
		nonEmptyCount++
	}
	// отчищаем все после найденных плиток
	clear(line[nonEmptyCount:])

	// обьединяем соседние плитки
	write := 0                             // куда записываем результат
	for read := 0; read < nonEmptyCount; { // проходимся только по непустым клеткам
		current := line[read]
		// если текущая и след плитка равны - мерджим
		if read+1 < nonEmptyCount && current == line[read+1] {
			doubled, doubleErr := current.Double()
			if doubleErr != nil {
				return 0, doubleErr
			}

			line[write] = doubled
			scoreDelta += uint64(doubled.Value())
			read += 2
		} else {
			// просто двигаем плитку(например смерджили 2 плитки,
			// надо подвинуть значение которое стояло после них)
			line[write] = current
			read++
		}
		// в любом случае двигаем указатель тк делали запись
		write++
	}

	// удаляем лишние позиции
	clear(line[write:])
	return scoreDelta, nil
}
