package game

// State содержит состояние одной игровой сессии
type State struct {
	board      Board
	movesLimit int
	movesUsed  int
	score      uint64
	finished   bool
}

// Board возвращает текущее игровое поле
func (s State) Board() Board {
	return s.board
}

// MovesLimit возвращает максимальное число валидных ходов
func (s State) MovesLimit() int {
	return s.movesLimit
}

// MovesUsed возвращает число выполненных валидных ходов
func (s State) MovesUsed() int {
	return s.movesUsed
}

// Score возвращает набранные очки
func (s State) Score() uint64 {
	return s.score
}

// IsFinished сообщает, завершена ли игровая сессия
func (s State) IsFinished() bool {
	return s.finished
}
