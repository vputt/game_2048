package game

import "errors"

var (
	// ErrInvalidBoardSize означает, что размер поля вне диапазона 2..64
	ErrInvalidBoardSize = errors.New("invalid board size: must be between 2 and 64")
	// ErrPositionOutOfBounds означает, что координаты позиции вне поля
	ErrPositionOutOfBounds = errors.New("position out of bounds: must be within the board size")
	// ErrCellOccupied означает, что клетка уже занята и нельзя поставить плитку
	ErrCellOccupied = errors.New("cell occupied: cannot place a tile in an occupied cell")
	// ErrNoEmptyCells означает, что на поле нет свободной клетки для новой плитки
	ErrNoEmptyCells = errors.New("no empty cells available for a new tile")
	// ErrInvalidDirection означает, что передано неизвестное направление сдвига
	ErrInvalidDirection = errors.New("invalid move direction")
	// ErrInvalidMove означает, что сдвиг не изменил игровое поле
	ErrInvalidMove = errors.New("invalid move: board did not change")
	// ErrGameFinished означает, что игра уже завершена и больше не принимает ходы
	ErrGameFinished = errors.New("game is already finished")
)
