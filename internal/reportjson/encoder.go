// Package reportjson преобразует отчёт симуляции в JSON
package reportjson

import (
	"cashbackmerge/internal/simulation"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
)

type reportJSON struct {
	Players                 int            `json:"players"`
	BoardSize               int            `json:"boardSize"`
	MovesLimit              int            `json:"movesLimit"`
	Seed                    uint64         `json:"seed"`
	StrategyName            string         `json:"strategy"`
	TotalScore              uint64         `json:"totalScore"`
	MaxScore                uint64         `json:"maxScore"`
	MaxRewardPlayers        int            `json:"maxRewardPlayers"`
	MaxRewardAllowedRate    string         `json:"maxRewardAllowedRate"`
	Status                  string         `json:"status"`
	MaxCashbackDistribution map[string]int `json:"maxCashbackDistribution"`
	RewardDistribution      map[string]int `json:"rewardDistribution"`
	AverageScore            float64        `json:"averageScore"`
	ActualMaxRewardRate     float64        `json:"actualMaxRewardRate"`
}

// Encode записывает отчёт симуляции в JSON
func Encode(w io.Writer, report simulation.Report) error {
	if w == nil {
		return errors.New("writer must not be nil")
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", " ")

	if err := encoder.Encode(toReportJSON(report)); err != nil {
		return fmt.Errorf("encode report JSON: %w", err)
	}
	return nil
}

func toReportJSON(report simulation.Report) reportJSON {
	distribution := make(map[string]int, len(report.MaxCashbackDistribution))

	for level, count := range report.MaxCashbackDistribution {
		key := strconv.FormatUint(uint64(level.Value()), 10)
		distribution[key] = count
	}

	actualRate := 0.0
	if report.Players > 0 {
		actualRate = float64(report.MaxRewardPlayers) / float64(report.Players)
	}

	return reportJSON{
		Players:                 report.Players,
		BoardSize:               report.BoardSize,
		MovesLimit:              report.MovesLimit,
		Seed:                    report.Seed,
		StrategyName:            report.StrategyName,
		MaxCashbackDistribution: distribution,
		RewardDistribution:      report.RewardDistribution,
		TotalScore:              report.TotalScore,
		AverageScore:            report.AverageScore(),
		MaxScore:                report.MaxScore,
		MaxRewardPlayers:        report.MaxRewardPlayers,
		ActualMaxRewardRate:     actualRate,
		MaxRewardAllowedRate:    report.MaxRewardAllowedRate.String(),
		Status:                  string(report.Status),
	}
}
