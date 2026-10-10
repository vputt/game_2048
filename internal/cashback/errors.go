package cashback

import "errors"

var (
	// ErrInvalidLevel означает, что уровень не является положительной степенью двойки.
	ErrInvalidLevel = errors.New("invalid level: must be a positive power of two")
	// ErrLevelOverflow означает, что уровень нельзя удвоить без переполнения uint64.
	ErrLevelOverflow = errors.New("level overflow: cannot double the level without exceeding uint64")
)
