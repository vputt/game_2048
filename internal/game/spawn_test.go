package game

import (
	"cashbackmerge/internal/campaign"
	"math/rand/v2"
	"testing"
)

func TestRandomSpawnLevelUsesWeightedIntervals(t *testing.T) {
	quarter := mustSpawnProbability(t, campaign.ProbabilityScale/4)
	half := mustSpawnProbability(t, campaign.ProbabilityScale/2)
	rules := []campaign.SpawnRule{
		{Cashback: newTestLevel(t, 1), Probability: quarter},
		{Cashback: newTestLevel(t, 2), Probability: half},
		{Cashback: newTestLevel(t, 4), Probability: quarter},
	}

	tests := []struct {
		name        string
		randomValue uint64
		want        uint32
	}{
		{name: "начало первого интервала", randomValue: 1, want: 1},
		{name: "конец первого интервала", randomValue: 1<<62 - 1, want: 1},
		{name: "начало второго интервала", randomValue: 1<<62 + 1, want: 2},
		{name: "конец второго интервала", randomValue: 3<<62 - 1, want: 2},
		{name: "начало третьего интервала", randomValue: 3<<62 + 1, want: 4},
		{name: "конец третьего интервала", randomValue: ^uint64(0), want: 4},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			currentGame := Game{
				spawnRules: rules,
				spawnTotal: campaign.ProbabilityScale,
				random:     rand.New(constantSource(test.randomValue)),
			}

			level, err := currentGame.randomSpawnLevel()
			if err != nil {
				t.Fatalf("randomSpawnLevel() вернул неожиданную ошибку: %v", err)
			}
			if level.Value() != test.want {
				t.Errorf("randomSpawnLevel() = %d, ожидалось %d", level.Value(), test.want)
			}
		})
	}
}

type constantSource uint64

func (s constantSource) Uint64() uint64 {
	return uint64(s)
}

func mustSpawnProbability(t *testing.T, units uint32) campaign.Probability {
	t.Helper()

	probability, err := campaign.NewProbability(units)
	if err != nil {
		t.Fatalf("NewProbability(%d) вернул неожиданную ошибку: %v", units, err)
	}
	return probability
}
