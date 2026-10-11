package game

import "cashbackmerge/internal/cashback"

// HasValidMoves сообщает, существует ли хотя бы одно направление сдвиг в котором изменит игровое поле
func (b Board) HasValidMoves() bool {
	hasTile := false
	hasEmptyCell := false

	for row := 0; row < b.Size(); row++ {
		for column := 0; column < b.Size(); column++ {
			index := row*b.size + column
			level := b.cells[index]
			if level.IsEmpty() {
				hasEmptyCell = true
				continue
			}

			hasTile = true

			if column+1 < b.Size() && canMerge(level, b.cells[index+1]) {
				return true
			}
			if row+1 < b.Size() && canMerge(level, b.cells[index+b.size]) {
				return true
			}
		}
	}

	return hasTile && hasEmptyCell
}

func canMerge(left, right cashback.Level) bool {
	if left.IsEmpty() || left != right {
		return false
	}

	_, err := left.Double()
	return err == nil
}
