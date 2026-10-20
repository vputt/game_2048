package campaign

import (
	"fmt"
	"strconv"
	"strings"
)

// ProbabilityScale задаёт количество миллионных долей в единичной вероятности.
const ProbabilityScale uint32 = 1_000_000

// Probability хранит вероятность в миллионных долях без потери точности
type Probability struct {
	units uint32
}

// NewProbability создаёт вероятность из количества миллионных долей
func NewProbability(units uint32) (Probability, error) {
	if units > ProbabilityScale {
		return Probability{}, ErrInvalidProbability
	}
	return Probability{units: units}, nil
}

// ParseDecimalProbability преобразует десятичную строку в точную вероятность от нуля до единицы
func ParseDecimalProbability(value string) (Probability, error) {
	if value == "" {
		return Probability{}, ErrInvalidProbability
	}

	dotIndex := -1
	for i := 0; i < len(value); i++ {
		if value[i] >= '0' && value[i] <= '9' {
			continue
		}
		if value[i] == '.' && dotIndex == -1 && i > 0 && i < len(value)-1 {
			dotIndex = i
			continue
		}
		return Probability{}, ErrInvalidProbability
	}

	integerPart := value
	fractionPart := ""

	if dotIndex >= 0 {
		integerPart = value[:dotIndex]
		fractionPart = value[dotIndex+1:]
	}

	if len(fractionPart) > 6 {
		return Probability{}, ErrInvalidProbability
	}

	var integerUnits uint32
	for i := 0; i < len(integerPart); i++ {
		integerUnits = integerUnits*10 + uint32(integerPart[i]-'0')
		if integerUnits > 1 {
			return Probability{}, ErrInvalidProbability
		}
	}

	var fractionUnits uint32
	for i := 0; i < len(fractionPart); i++ {
		fractionUnits = fractionUnits*10 + uint32(fractionPart[i]-'0')
	}

	for i := len(fractionPart); i < 6; i++ {
		fractionUnits *= 10
	}

	if integerUnits == 1 {
		// Допустимы 1, 1.0, 1.000000, но не 1.1 например
		if fractionUnits != 0 {
			return Probability{}, ErrInvalidProbability
		}
		return NewProbability(ProbabilityScale)
	}
	return NewProbability(fractionUnits)
}

// Units возвращает вероятность в миллионных долях
func (p Probability) Units() uint32 {
	return p.units
}

// String возвращает точную десятичную запись вероятности
func (p Probability) String() string {
	integer := p.units / ProbabilityScale
	fraction := p.units % ProbabilityScale

	if fraction == 0 {
		return strconv.FormatUint(uint64(integer), 10)
	}

	fractionText := fmt.Sprintf("%06d", fraction)
	fractionText = strings.TrimRight(fractionText, "0")

	return fmt.Sprintf("%d.%s", integer, fractionText)
}
