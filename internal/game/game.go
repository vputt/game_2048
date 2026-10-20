package game

import (
	"cashbackmerge/internal/campaign"
	"fmt"
	"math/rand/v2"
	"slices"
)

// Game представляет одну активную игровую сессию и владеет её состоянием
// и последовательностью случайных значений
type Game struct {
	state      State
	spawnRules []campaign.SpawnRule
	spawnTotal uint32
	random     *rand.Rand
}

// NewGame создаёт воспроизводимую игровую сессию с двумя начальными плитками
func NewGame(config campaign.Config, seed uint64) (*Game, error) {
	board, err := NewBoard(config.BoardSize)
	if err != nil {
		return nil, err
	}

	spawnRules := slices.Clone(config.SpawnRules)
	var spawnTotal uint32
	for _, rule := range spawnRules {
		spawnTotal += rule.Probability.Units()
	}

	game := &Game{
		state: State{
			board:      board,
			movesLimit: config.MovesLimit,
		},
		spawnRules: spawnRules,
		spawnTotal: spawnTotal,
		random:     rand.New(rand.NewPCG(seed, 0)),
	}

	for tileIndex := range 2 {
		if err = game.placeRandomTile(&game.state.board); err != nil {
			return nil, fmt.Errorf("place initial tile %d: %w", tileIndex+1, err)
		}
	}

	return game, nil
}

// State возвращает независимый снимок текущего состояния игры
func (g *Game) State() State {
	state := g.state
	state.board = g.state.board.Clone()
	return state
}

// Move выполняет ход в указанном направлении и обновляет состояние игры,
// невалидный ход не меняет поле, счёт и количество использованных ходов
func (g *Game) Move(direction Direction) error {
	if g.state.finished {
		return ErrGameFinished
	}

	shifted, scoreDelta, changed, err := g.state.board.Shift(direction)
	if err != nil {
		return err
	}
	if !changed {
		return ErrInvalidMove
	}

	if err = g.placeRandomTile(&shifted); err != nil {
		return fmt.Errorf("place tile after move: %w", err)
	}

	g.state.board = shifted
	g.state.movesUsed++
	g.state.score += scoreDelta
	g.state.finished = g.state.movesUsed >= g.state.movesLimit || !g.state.board.HasValidMoves()

	return nil
}
