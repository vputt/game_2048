// Package campaignjson загружает JSON и преобразует его в доменную конфигурацию кампании
package campaignjson

import (
	"cashbackmerge/internal/campaign"
	"cashbackmerge/internal/cashback"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// configJSON описывает внешний JSON-формат до преобразования в доменные типы
type configJSON struct {
	BoardSize            int             `json:"boardSize"`
	MovesLimit           int             `json:"movesLimit"`
	SpawnRules           []spawnRuleJSON `json:"spawnRules"`
	MaxRewardCashback    string          `json:"maxRewardCashback"`
	MaxRewardAllowedRate string          `json:"maxRewardAllowedRate"`
	Rewards              []rewardJSON    `json:"rewards"`
}

type spawnRuleJSON struct {
	Cashback    string `json:"cashback"`
	Probability string `json:"probability"`
}

type rewardJSON struct {
	Cashback string `json:"cashback"`
	Name     string `json:"name"`
}

// Decode читает один JSON-объект и преобразует его в проверенную конфигурацию кампании
func Decode(reader io.Reader) (campaign.Config, error) {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()

	var raw configJSON
	if err := decoder.Decode(&raw); err != nil {
		return campaign.Config{}, fmt.Errorf("decode campaign config: %w", err)
	}

	if err := ensureJSONEnd(decoder); err != nil {
		return campaign.Config{}, err
	}

	config, err := parseConfig(raw)
	if err != nil {
		return campaign.Config{}, fmt.Errorf("parse campaign config: %w", err)
	}

	return config, nil
}

func parseConfig(raw configJSON) (campaign.Config, error) {
	maxRewardCashback, err := cashback.ParseLevel(raw.MaxRewardCashback)
	if err != nil {
		return campaign.Config{}, fmt.Errorf("maxRewardCashback: %w", err)
	}

	maxRewardAllowedRate, err := campaign.ParseDecimalProbability(raw.MaxRewardAllowedRate)
	if err != nil {
		return campaign.Config{}, fmt.Errorf("maxRewardAllowedRate: %w", err)
	}

	spawnRules, err := parseSpawnRules(raw.SpawnRules)
	if err != nil {
		return campaign.Config{}, fmt.Errorf("spawnRules: %w", err)
	}

	rewards, err := parseRewards(raw.Rewards)
	if err != nil {
		return campaign.Config{}, fmt.Errorf("rewards: %w", err)
	}

	config, err := campaign.NewConfig(
		raw.BoardSize,
		raw.MovesLimit,
		spawnRules,
		maxRewardCashback,
		maxRewardAllowedRate,
		rewards,
	)
	if err != nil {
		return campaign.Config{}, fmt.Errorf("validate campaign config: %w", err)
	}

	return config, nil
}

func parseSpawnRules(rawRules []spawnRuleJSON) ([]campaign.SpawnRule, error) {
	spawnRules := make([]campaign.SpawnRule, len(rawRules))

	for index, rule := range rawRules {
		level, err := cashback.ParseLevel(rule.Cashback)
		if err != nil {
			return nil, fmt.Errorf("[%d].cashback: %w", index, err)
		}

		probability, err := campaign.ParseDecimalProbability(rule.Probability)
		if err != nil {
			return nil, fmt.Errorf("[%d].probability: %w", index, err)
		}

		spawnRules[index] = campaign.SpawnRule{
			Cashback:    level,
			Probability: probability,
		}
	}
	return spawnRules, nil
}

func parseRewards(rawRewards []rewardJSON) ([]campaign.Reward, error) {
	rewards := make([]campaign.Reward, len(rawRewards))
	for index, reward := range rawRewards {
		level, err := cashback.ParseLevel(reward.Cashback)
		if err != nil {
			return nil, fmt.Errorf("[%d].cashback: %w", index, err)
		}

		rewards[index] = campaign.Reward{
			Cashback: level,
			Name:     reward.Name,
		}
	}
	return rewards, nil
}

func ensureJSONEnd(decoder *json.Decoder) error {
	var extra json.RawMessage
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("decode campaign config tail: %w", err)
	}

	return errors.New("decode campaign config: multiple JSON values")
}
