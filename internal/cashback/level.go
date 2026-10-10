// Package cashback содержит точный доменный тип уровня кэшбэка,
// используемый игровыми плитками и наградами
package cashback

import (
	"fmt"
	"strconv"
)

// Level представляет точный уровень кэшбэка игровой плитки
type Level struct {
	value uint64
}

// NewLevel создаёт уровень кэшбэка из положительной степени двойки
func NewLevel(value uint64) (Level, error) {
	if value > 0 && value&(value-1) == 0 {
		return Level{value: value}, nil
	}
	return Level{}, ErrInvalidLevel
}

// Value возвращает числовое значение уровня кэшбэка
func (l Level) Value() uint64 {
	return l.value
}

// IsEmpty сообщает, обозначает ли уровень пустую клетку поля
func (l Level) IsEmpty() bool {
	return l.value == 0
}

// Double возвращает новый уровень с удвоенным кэшбэком
func (l Level) Double() (Level, error) {
	if l.IsEmpty() {
		return Level{}, ErrInvalidLevel
	}

	if l.value > ^uint64(0)/2 {
		return Level{}, ErrLevelOverflow
	}

	return Level{value: l.value * 2}, nil
}

// ParseLevel преобразует десятичную строку в проверенный уровень кэшбэка.
func ParseLevel(value string) (Level, error) {
	valueUint, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return Level{}, fmt.Errorf("%w: %q", ErrInvalidLevel, value)
	}

	level, err := NewLevel(valueUint)
	if err != nil {
		return Level{}, fmt.Errorf("%w: %q", err, value)
	}

	return level, nil
}
