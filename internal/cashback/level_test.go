package cashback

import (
	"errors"
	"testing"
)

func TestNewLevel(t *testing.T) {
	tests := []struct {
		name    string
		input   uint32
		wantErr error
	}{
		{name: "valid level 1", input: 1},
		{name: "valid level 2", input: 2},
		{name: "valid level 4", input: 4},
		{name: "valid level 32", input: 32},
		{name: "valid largest power", input: uint32(1) << 31},
		{name: "invalid level 0", input: 0, wantErr: ErrInvalidLevel},
		{name: "invalid level 3", input: 3, wantErr: ErrInvalidLevel},
		{name: "invalid level 6", input: 6, wantErr: ErrInvalidLevel},
		{name: "invalid max uint32", input: ^uint32(0), wantErr: ErrInvalidLevel},
		{name: "invalid large odd level", input: (uint32(1) << 31) + 1, wantErr: ErrInvalidLevel},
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
		input   uint32
		want    uint32
		wantErr error
	}{
		{name: "one", input: 1, want: 2},
		{name: "thirty two", input: 32, want: 64},
		{name: "largest safe", input: uint32(1) << 30, want: uint32(1) << 31},
		{name: "overflow", input: uint32(1) << 31, wantErr: ErrLevelOverflow},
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

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    uint32
		wantErr bool
	}{
		{name: "единица", input: "1", want: 1},
		{name: "тридцать два", input: "32", want: 32},
		{name: "максимальная степень uint32", input: "2147483648", want: uint32(1) << 31},
		{name: "ноль", input: "0", wantErr: true},
		{name: "не степень двойки", input: "3", wantErr: true},
		{name: "переполнение uint32", input: "4294967296", wantErr: true},
		{name: "отрицательное число", input: "-1", wantErr: true},
		{name: "не число", input: "abc", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, err := ParseLevel(tt.input)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidLevel) {
					t.Fatalf("ParseLevel(%q) вернул ошибку %v, ожидалась %v", tt.input, err, ErrInvalidLevel)
				}
				return
			}

			if err != nil {
				t.Fatalf("ParseLevel(%q) вернул неожиданную ошибку: %v", tt.input, err)
			}
			if level.Value() != tt.want {
				t.Errorf("ParseLevel(%q).Value() = %d, ожидалось %d", tt.input, level.Value(), tt.want)
			}
		})
	}
}

func mustNewLevel(t *testing.T, value uint32) Level {
	t.Helper()

	level, err := NewLevel(value)
	if err != nil {
		t.Fatalf("NewLevel(%d) вернул неожиданную ошибку: %v", value, err)
	}

	return level
}
