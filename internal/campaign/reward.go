package campaign

import (
	"cashbackmerge/internal/cashback"
	"math/bits"
)

// RewardFor возвращает награду за максимальный достигнутый уровень cashback
func (c Config) RewardFor(maxReached cashback.Level) (Reward, error) {
	if maxReached.IsEmpty() {
		return Reward{}, cashback.ErrInvalidLevel
	}

	if err := validateRewardTable(c.MaxRewardCashback, c.Rewards); err != nil {
		return Reward{}, err
	}

	temp := maxReached.Value()
	if maxReached.Value() > c.MaxRewardCashback.Value() {
		temp = c.Rewards[len(c.Rewards)-1].Cashback.Value()
	}

	k := bits.TrailingZeros32(temp)
	return c.Rewards[k], nil
}
