package reportjson

import (
	"bytes"
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/cashback"
	"cashbackmerge/internal/simulation"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestEncode(t *testing.T) {
	level8 := mustLevel(t, 8)
	level16 := mustLevel(t, 16)
	allowedRate := mustProbability(t, "0.2")
	report := simulation.Report{
		Players:                 2,
		BoardSize:               5,
		MovesLimit:              50,
		Seed:                    42,
		StrategyName:            "random",
		TotalScore:              9,
		MaxScore:                6,
		MaxRewardPlayers:        1,
		MaxRewardAllowedRate:    allowedRate,
		Status:                  simulation.StatusFailed,
		MaxCashbackDistribution: map[cashback.Level]int{level8: 1, level16: 1},
		RewardDistribution:      map[string]int{"small": 1, "large": 1},
	}

	var output bytes.Buffer
	if err := Encode(&output, report); err != nil {
		t.Fatalf("Encode() вернул неожиданную ошибку: %v", err)
	}

	var got reportJSON
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatalf("Encode() создал невалидный JSON: %v", err)
	}

	want := reportJSON{
		Players:                 2,
		BoardSize:               5,
		MovesLimit:              50,
		Seed:                    42,
		StrategyName:            "random",
		TotalScore:              9,
		AverageScore:            4.5,
		MaxScore:                6,
		MaxRewardPlayers:        1,
		ActualMaxRewardRate:     0.5,
		MaxRewardAllowedRate:    "0.2",
		Status:                  "FAILED",
		MaxCashbackDistribution: map[string]int{"8": 1, "16": 1},
		RewardDistribution:      map[string]int{"small": 1, "large": 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Encode() = %+v, ожидалось %+v", got, want)
	}
}

func TestEncodePropagatesWriterError(t *testing.T) {
	wantErr := errors.New("write failed")

	err := Encode(errorWriter{err: wantErr}, simulation.Report{})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Encode() вернул ошибку %v, ожидалась обёрнутая %v", err, wantErr)
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func mustLevel(t *testing.T, value uint32) cashback.Level {
	t.Helper()

	level, err := cashback.NewLevel(value)
	if err != nil {
		t.Fatalf("NewLevel(%d) вернул неожиданную ошибку: %v", value, err)
	}
	return level
}

func mustProbability(t *testing.T, value string) campaign.Probability {
	t.Helper()

	probability, err := campaign.ParseDecimalProbability(value)
	if err != nil {
		t.Fatalf("ParseDecimalProbability(%q) вернул неожиданную ошибку: %v", value, err)
	}
	return probability
}
