package textview

import (
	"bytes"
	"cashbackmerge/internal/cashback"
	"cashbackmerge/internal/game"
	"errors"
	"testing"
)

func TestRenderBoard(t *testing.T) {
	t.Parallel()

	board, err := game.NewBoard(2)
	if err != nil {
		t.Fatalf("NewBoard() вернул неожиданную ошибку: %v", err)
	}

	levelOne, err := cashback.NewLevel(1)
	if err != nil {
		t.Fatalf("NewLevel(1) вернул неожиданную ошибку: %v", err)
	}
	levelSixteen, err := cashback.NewLevel(16)
	if err != nil {
		t.Fatalf("NewLevel(16) вернул неожиданную ошибку: %v", err)
	}

	board, err = board.Place(game.Position{Row: 0, Column: 0}, levelOne)
	if err != nil {
		t.Fatalf("Place() вернул неожиданную ошибку: %v", err)
	}
	board, err = board.Place(game.Position{Row: 1, Column: 1}, levelSixteen)
	if err != nil {
		t.Fatalf("Place() вернул неожиданную ошибку: %v", err)
	}

	var output bytes.Buffer
	if err = RenderBoard(&output, board); err != nil {
		t.Fatalf("RenderBoard() вернул неожиданную ошибку: %v", err)
	}

	const want = "1 .\n. 16\n"
	if got := output.String(); got != want {
		t.Errorf("RenderBoard() вывел %q, ожидалось %q", got, want)
	}
}

func TestRenderBoardReturnsWriterError(t *testing.T) {
	t.Parallel()

	board, err := game.NewBoard(2)
	if err != nil {
		t.Fatalf("NewBoard() вернул неожиданную ошибку: %v", err)
	}

	wantErr := errors.New("write failed")
	err = RenderBoard(errorWriter{err: wantErr}, board)
	if !errors.Is(err, wantErr) {
		t.Fatalf("RenderBoard() вернул ошибку %v, ожидалась %v", err, wantErr)
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}
