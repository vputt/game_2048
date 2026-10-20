package game

import (
	"cashbackmerge/internal/cashback"
	"reflect"
	"slices"
	"testing"
)

func FuzzBoardShiftPreservesInvariants(f *testing.F) {
	// Начальные примеры выполняются обычным go test и тут служат базой
	f.Add([]byte{1, 1, 2, 0}, uint8(Left))
	f.Add([]byte{1, 2, 4, 8, 8, 4, 2, 1}, uint8(Up))
	f.Add([]byte{0, 1, 0, 2, 0, 4, 0, 8}, uint8(Right))

	f.Fuzz(func(t *testing.T, values []byte, rawDirection uint8) {
		board := fuzzBoard(t, values)
		before := board.Clone()
		// Любое сгенерированное число приводим к одному из четырёх направлений
		direction := Direction(rawDirection % uint8(Right+1))

		shifted, _, changed, err := board.Shift(direction)
		if err != nil {
			t.Fatalf("Shift(%d) вернул неожиданную ошибку: %v", direction, err)
		}

		// Сдвиг не меняет размер поля и общую сумму значений плиток
		if board.Size() != shifted.Size() {
			t.Errorf("размер поля изменился: до %d, после %d", board.Size(), shifted.Size())
		}
		if sumLevels(board) != sumLevels(shifted) {
			t.Errorf("сумма плиток изменилась: до %d, после %d", sumLevels(board), sumLevels(shifted))
		}

		// Shift является чистой операцией и не изменяет исходную доску
		if !reflect.DeepEqual(board, before) {
			t.Error("Shift() изменил исходную доску")
		}

		// Флаг changed обязан точно отражать отличие результата от исходного поля
		boardsDiffer := !slices.Equal(board.cells, shifted.cells)
		if changed != boardsDiffer {
			t.Errorf("changed = %t, фактическое отличие досок = %t", changed, boardsDiffer)
		}

		// После хода в каждой линии все плитки прижаты к выбранному краю
		if !isCompressedToEdge(shifted, direction) {
			t.Error("после Shift() между выбранным краем и плитками остались пустые клетки")
		}
	})
}

func FuzzBoardShiftDoesNotMergeTileTwice(f *testing.F) {
	// Проверяем разные уровни и все направления
	f.Add(uint8(0), uint8(Left))
	f.Add(uint8(4), uint8(Right))
	f.Add(uint8(8), uint8(Up))
	f.Add(uint8(12), uint8(Down))

	f.Fuzz(func(t *testing.T, rawExponent, rawDirection uint8) {
		direction := Direction(rawDirection % uint8(Right+1))
		// Ограничиваем степень диапазоном 0..29, чтобы value*2 помещалось в uint32
		exponent := rawExponent % 30
		value := uint32(1) << exponent
		board, err := NewBoard(DefaultBoardSize)
		if err != nil {
			t.Fatalf("NewBoard() вернул неожиданную ошибку: %v", err)
		}

		// Строим одну логическую линию одинаково для любого направления
		input := []uint32{value, value, value * 2, 0}
		for offset, levelValue := range input {
			if levelValue == 0 {
				continue
			}
			level, levelErr := cashback.NewLevel(levelValue)
			if levelErr != nil {
				t.Fatalf("NewLevel(%d) вернул неожиданную ошибку: %v", levelValue, levelErr)
			}
			position := linePosition(direction, 0, offset, board.Size())
			board.cells[position.Row*board.size+position.Column] = level
		}

		shifted, scoreDelta, changed, err := board.Shift(direction)
		if err != nil {
			t.Fatalf("Shift(%d) вернул неожиданную ошибку: %v", direction, err)
		}
		if !changed {
			t.Fatal("Shift() должен изменить тестовую линию")
		}
		if scoreDelta != uint64(value*2) {
			t.Errorf("scoreDelta = %d, ожидалось %d", scoreDelta, value*2)
		}

		// Новая 2x не должна повторно объединиться с исходной плиткой 2x
		want := []uint32{value * 2, value * 2, 0, 0}
		for offset, wantValue := range want {
			position := linePosition(direction, 0, offset, shifted.Size())
			got := shifted.cells[position.Row*shifted.size+position.Column].Value()
			if got != wantValue {
				t.Errorf("позиция %d: получено %d, ожидалось %d", offset, got, wantValue)
			}
		}
	})
}

func FuzzGameIsReproducible(f *testing.F) {
	// Включаем обычный, нулевой и максимальный seed
	f.Add(uint64(0), []byte{0, 1, 2, 3})
	f.Add(uint64(42), []byte{3, 2, 1, 0, 3, 3, 2})
	f.Add(^uint64(0), []byte{1, 1, 0, 2})

	f.Fuzz(func(t *testing.T, seed uint64, rawMoves []byte) {
		// Две игры получают одинаковые конфигурацию и seed
		config := newGameTestConfig(t)
		first, err := NewGame(config, seed)
		if err != nil {
			t.Fatalf("первый NewGame() вернул неожиданную ошибку: %v", err)
		}
		second, err := NewGame(config, seed)
		if err != nil {
			t.Fatalf("второй NewGame() вернул неожиданную ошибку: %v", err)
		}

		if !reflect.DeepEqual(first.State(), second.State()) {
			t.Fatal("одинаковый seed создал разные начальные состояния")
		}

		// Ограничение защищает один fuzz-вызов от слишком длинного входного среза
		const maxMoves = 128
		for moveIndex, rawMove := range rawMoves[:min(len(rawMoves), maxMoves)] {
			direction := Direction(rawMove % uint8(Right+1))
			firstErr := first.Move(direction)
			secondErr := second.Move(direction)
			sameErrors := firstErr == nil && secondErr == nil
			if firstErr != nil && secondErr != nil {
				sameErrors = firstErr.Error() == secondErr.Error()
			}
			if !sameErrors {
				t.Fatalf("ход %d: ошибки различаются: %v и %v", moveIndex, firstErr, secondErr)
			}
			if !reflect.DeepEqual(first.State(), second.State()) {
				t.Fatalf("ход %d: состояния игр различаются", moveIndex)
			}
		}
	})
}

func fuzzBoard(t *testing.T, values []byte) Board {
	t.Helper()

	board, err := NewBoard(DefaultBoardSize)
	if err != nil {
		t.Fatalf("NewBoard() вернул неожиданную ошибку: %v", err)
	}
	// Каждый байт кодирует empty либо один из уровней 1, 2, 4, 8, 16, 32
	for index := range board.cells {
		if index >= len(values) {
			break
		}
		encoded := values[index] % 7
		if encoded == 0 {
			continue
		}
		level, levelErr := cashback.NewLevel(uint32(1) << (encoded - 1))
		if levelErr != nil {
			t.Fatalf("NewLevel() вернул неожиданную ошибку: %v", levelErr)
		}
		board.cells[index] = level
	}
	return board
}

func isCompressedToEdge(board Board, direction Direction) bool {
	for lineIndex := range board.Size() {
		emptyFound := false
		for offset := range board.Size() {
			position := linePosition(direction, lineIndex, offset, board.Size())
			level := board.cells[position.Row*board.size+position.Column]
			if level.IsEmpty() {
				emptyFound = true
				continue
			}
			if emptyFound {
				return false
			}
		}
	}
	return true
}

func sumLevels(board Board) uint64 {
	var sum uint64
	for _, level := range board.cells {
		sum += uint64(level.Value())
	}
	return sum
}
