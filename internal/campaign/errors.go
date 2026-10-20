package campaign

import "errors"

var (
	// ErrInvalidBoardSize означает, что размер игрового поля находится вне допустимого диапазона
	ErrInvalidBoardSize = errors.New("board size must be between 2 and 64")
	// ErrInvalidMovesLimit означает, что лимит ходов неположительный
	ErrInvalidMovesLimit = errors.New("moves limit must be positive")
	// ErrEmptySpawnRules означает, что правила появления плиток не заданы
	ErrEmptySpawnRules = errors.New("spawn rules must not be empty")
	// ErrDuplicateSpawnLevel означает, что несколько правил задают один уровень кэшбэка
	ErrDuplicateSpawnLevel = errors.New("spawn rules must contain unique cashback levels")
	// ErrInvalidProbability означает, что вероятность имеет недопустимое значение или формат
	ErrInvalidProbability = errors.New("probability must be a decimal between 0 and 1 with at most six fractional digits")
	// ErrInvalidProbabilitySum означает, что сумма вероятностей появления плиток не равна единице
	ErrInvalidProbabilitySum = errors.New("spawn probabilities must sum to 1")
	// ErrInvalidRewardTable означает, что таблица наград не задаёт награду для каждого уровня
	ErrInvalidRewardTable = errors.New("reward table must contain every cashback level from 1 to the maximum reward cashback")
)
