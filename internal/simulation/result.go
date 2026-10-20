package simulation

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/cashback"
)

// Result содержит итог одной завершённой игры
type Result struct {
	MaxCashback cashback.Level
	Reward      campaign.Reward
	Score       uint64
}

// ReportStatus показывает, соблюдено ли ограничение на максимальную награду
type ReportStatus string

// Статусы проверки допустимой доли максимальной награды
const (
	StatusOK     ReportStatus = "OK"
	StatusFailed ReportStatus = "FAILED"
)

// Report содержит агрегированные результаты серии игр
type Report struct {
	Players                 int
	BoardSize               int
	MovesLimit              int
	Seed                    uint64
	StrategyName            string
	TotalScore              uint64
	MaxScore                uint64
	MaxRewardPlayers        int
	MaxRewardAllowedRate    campaign.Probability
	Status                  ReportStatus
	MaxCashbackDistribution map[cashback.Level]int
	RewardDistribution      map[string]int
}

// AverageScore возвращает средний счёт одной игры
func (r Report) AverageScore() float64 {
	if r.Players == 0 {
		return 0
	}

	return float64(r.TotalScore) / float64(r.Players)
}
