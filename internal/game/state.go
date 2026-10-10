package game

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/cashback"
	"math/rand/v2"
)

// State содержит состояние одной игровой сессии
type State struct {
	board      Board
	movesLimit int
	movesUsed  int
	score      uint64
	finished   bool
}

// NewInitialState создаёт воспроизводимое начальное состояние с двумя плитками
func NewInitialState(config campaign.Config, seed uint64) (State, error) {
	board, err := NewBoard(DefaultBoardSize)
	if err != nil {
		return State{}, err
	}

	random := rand.New(rand.NewPCG(seed, 0))
	for range 2 {
		board, err = placeRandomTile(board, config.SpawnRules, random)
		if err != nil {
			return State{}, err
		}
	}

	return State{
		board:      board,
		movesLimit: config.MovesLimit,
	}, nil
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

func placeRandomTile(board Board, spawnRules []campaign.SpawnRule, random *rand.Rand) (Board, error) {
	emptyPositions := board.EmptyPositions()
	if len(emptyPositions) == 0 {
		return Board{}, ErrNoEmptyCells
	}

	level, err := randomSpawnLevel(spawnRules, random)
	if err != nil {
		return Board{}, err
	}

	position := emptyPositions[random.IntN(len(emptyPositions))]
	return board.Place(position, level)
}

func randomSpawnLevel(spawnRules []campaign.SpawnRule, random *rand.Rand) (cashback.Level, error) {
	// total задаёт верхнюю границу для взвешенного выбора.
	// Для правил из проверенного Config он равен 1_000_000

	var total uint32
	for _, rule := range spawnRules {
		total += rule.Probability.Units()
	}
	if total == 0 {
		return cashback.Level{}, campaign.ErrInvalidProbabilitySum
	}

	ticket := random.Uint32N(total)

	var cumulative uint32
	for _, rule := range spawnRules {
		cumulative += rule.Probability.Units()
		if ticket < cumulative {
			return rule.Cashback, nil
		}
	}

	return cashback.Level{}, campaign.ErrInvalidProbabilitySum
}
