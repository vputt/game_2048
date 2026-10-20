// Package simulation запускает воспроизводимые серии игр и собирает статистику
package simulation

import "cashbackmerge/internal/game"

// Strategy выбирает следующий ход на основании текущего состояния доски
type Strategy interface {
	ChooseMove(game.Board) (game.Direction, error)
}

// StrategyFactory описывает стратегию и создаёт её независимый экземпляр для одной игры
type StrategyFactory struct {
	Name   string
	Create func(seed uint64) Strategy
}
