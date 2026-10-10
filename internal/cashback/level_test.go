package cashback

import (
	"errors"
	"testing"
)

func TestNewLevel(t *testing.T) {
	tests := []struct {
		name    string
		input   uint64
		wantErr error
	}{
		{name: "valid level 1", input: 1},
		{name: "valid level 2", input: 2},
		{name: "valid level 4", input: 4},
		{name: "valid level 32", input: 32},
		{name: "valid largest power", input: uint64(1) << 63},
		{name: "invalid level 0", input: 0, wantErr: ErrInvalidLevel},
		{name: "invalid level 3", input: 3, wantErr: ErrInvalidLevel},
		{name: "invalid level 6", input: 6, wantErr: ErrInvalidLevel},
		{name: "invalid max uint64", input: ^uint64(0), wantErr: ErrInvalidLevel},
		{name: "invalid large odd level", input: (uint64(1) << 63) + 1, wantErr: ErrInvalidLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewLevel(tt.input)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewLevel(%d) error = %v, want %v", tt.input, err, tt.wantErr)
				}
				if !got.IsEmpty() {
					t.Errorf("NewLevel(%d) вернул непустой Level при ошибке", tt.input)
				}

				return
			}

			if err != nil {
				t.Fatalf("NewLevel(%d) вернул неожиданную ошибку: %v", tt.input, err)
			}
			if got.Value() != tt.input {
				t.Errorf("NewLevel(%d).Value() = %d, want %d", tt.input, got.Value(), tt.input)
			}
		})
	}
}

func TestLevelZeroValue(t *testing.T) {
	if !(Level{}).IsEmpty() {
		t.Error("Level{} должен обозначать пустую клетку")
	}

	level := mustNewLevel(t, 1)
	if level.IsEmpty() {
		t.Error("созданный через NewLevel уровень не должен быть пустым")
	}
}

func TestLevelDouble(t *testing.T) {
	tests := []struct {
		name    string
		input   uint64
		want    uint64
		wantErr error
	}{
		{name: "one", input: 1, want: 2},
		{name: "thirty two", input: 32, want: 64},
		{name: "largest safe", input: uint64(1) << 62, want: uint64(1) << 63},
		{name: "overflow", input: uint64(1) << 63, wantErr: ErrLevelOverflow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level := mustNewLevel(t, tt.input)

			got, err := level.Double()
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Double() error = %v, want %v", err, tt.wantErr)
				}
				if !got.IsEmpty() {
					t.Error("Double вернул непустой Level при ошибке")
				}
			} else {
				if err != nil {
					t.Fatalf("Double() вернул неожиданную ошибку: %v", err)
				}
				if got.Value() != tt.want {
					t.Errorf("Double().Value() = %d, want %d", got.Value(), tt.want)
				}
			}

			if level.Value() != tt.input {
				t.Errorf("Double изменил исходный Level: got %d, want %d", level.Value(), tt.input)
			}
		})
	}
}

func TestEmptyLevelCannotBeDoubled(t *testing.T) {
	got, err := (Level{}).Double()
	if !errors.Is(err, ErrInvalidLevel) {
		t.Fatalf("Double() error = %v, want %v", err, ErrInvalidLevel)
	}
	if !got.IsEmpty() {
		t.Error("Double вернул непустой Level для пустой клетки")
	}
}

func mustNewLevel(t *testing.T, value uint64) Level {
	t.Helper()

	level, err := NewLevel(value)
	if err != nil {
		t.Fatalf("NewLevel(%d) вернул неожиданную ошибку: %v", value, err)
	}

	return level
}
