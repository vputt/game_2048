package game

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/cashback"
)

func (g *Game) placeRandomTile(board *Board) error {
	emptyCount := 0
	for _, level := range board.cells {
		if level.IsEmpty() {
			emptyCount++
		}
	}
	if emptyCount == 0 {
		return ErrNoEmptyCells
	}

	level, err := g.randomSpawnLevel()
	if err != nil {
		return err
	}

	emptyIndex := g.random.IntN(emptyCount)
	for index, current := range board.cells {
		if !current.IsEmpty() {
			continue
		}
		if emptyIndex == 0 {
			board.cells[index] = level
			return nil
		}
		emptyIndex--
	}

	return ErrNoEmptyCells
}

func (g *Game) randomSpawnLevel() (cashback.Level, error) {
	if g.spawnTotal == 0 {
		return cashback.Level{}, campaign.ErrInvalidProbabilitySum
	}

	ticket := g.random.Uint32N(g.spawnTotal)

	var cumulative uint32
	for _, rule := range g.spawnRules {
		cumulative += rule.Probability.Units()
		if ticket < cumulative {
			return rule.Cashback, nil
		}
	}

	return cashback.Level{}, campaign.ErrInvalidProbabilitySum
}
