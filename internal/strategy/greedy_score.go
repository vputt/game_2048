package strategy

import (
	"cashbackmerge/internal/game"
	"fmt"
)

// GreedyScore выбирает ход с наибольшим приростом score
// При равном приросте предпочитает поле с большим числом свободных клеток
type GreedyScore struct{}

// NewGreedyScore создаёт стратегию жадного выбора хода
func NewGreedyScore() *GreedyScore {
	return &GreedyScore{}
}

// Name возвращает название стратегии
func (g *GreedyScore) Name() string {
	return "greedy-score"
}

// ChooseMove выбирает лучший допустимый ход, не изменяя исходную доску
func (g *GreedyScore) ChooseMove(board game.Board) (game.Direction, error) {
	directions, err := board.ValidDirections()
	if err != nil {
		return 0, fmt.Errorf("get valid directions: %w", err)
	}
	if len(directions) == 0 {
		return 0, ErrNoValidDirections
	}

	var bestDirection game.Direction
	var bestScore uint64
	bestEmptyCells := 0
	bestFound := false

	for _, direction := range directions {
		nextBoard, scoreDelta, _, shiftErr := board.Shift(direction)
		if shiftErr != nil {
			return 0, fmt.Errorf("evaluate direction %d: %w", direction, shiftErr)
		}
		emptyCells := len(nextBoard.EmptyPositions())

		if !bestFound || scoreDelta > bestScore || scoreDelta == bestScore && emptyCells > bestEmptyCells {
			bestDirection = direction
			bestScore = scoreDelta
			bestEmptyCells = emptyCells
			bestFound = true
		}
	}

	return bestDirection, nil
}
