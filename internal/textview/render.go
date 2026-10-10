// Package textview преобразует игровое состояние в консольное текстовое представление.
package textview

import (
	"cashbackmerge/internal/game"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// RenderBoard выводит поле по строкам: точка обозначает пустую клетку,
// остальные клетки содержат числовой уровень кэшбэка
func RenderBoard(writer io.Writer, board game.Board) error {
	var builder strings.Builder

	for row := range board.Size() {
		if row > 0 {
			builder.WriteByte('\n')
		}

		for column := range board.Size() {
			if column > 0 {
				builder.WriteByte(' ')
			}

			level, err := board.LevelAt(game.Position{Row: row, Column: column})
			if err != nil {
				return fmt.Errorf("get level at row %d, column %d: %w", row, column, err)
			}
			if level.IsEmpty() {
				builder.WriteByte('.')
				continue
			}
			builder.WriteString(strconv.FormatUint(uint64(level.Value()), 10))
		}
	}
	builder.WriteByte('\n')

	if _, err := io.WriteString(writer, builder.String()); err != nil {
		return fmt.Errorf("write board: %w", err)
	}
	return nil
}
