// Package strategy содержит стратегии выбора следующего хода в Cashback Merge
package strategy

import (
	"cashbackmerge/internal/game"
	"errors"
	"fmt"
	"math/rand/v2"
)

// ErrNoValidDirections означает, что нет доступных направлений хода
var ErrNoValidDirections = errors.New("no valid directions")

// Random равновероятно выбирает одно из доступных направлений
type Random struct {
	random *rand.Rand
}

// NewRandom создает воспроизводимость стратегии
func NewRandom(seed uint64) *Random {
	return &Random{random: rand.New(rand.NewPCG(seed, 0))}
}

// Name возвращает название стратегии
func (r *Random) Name() string {
	return "random"
}

// ChooseMove выбирает одно из доступных направлнией
func (r *Random) ChooseMove(board game.Board) (game.Direction, error) {
	directions, err := board.ValidDirections()
	if err != nil {
		return 0, fmt.Errorf("get valid directions: %w", err)
	}

	if len(directions) == 0 {
		return 0, ErrNoValidDirections
	}

	index := r.random.IntN(len(directions))
	return directions[index], nil

}
