package game

// Direction задаёт направление сдвига плиток на игровом поле.
type Direction uint8

const (
	// Up сдвигает плитки к верхнему краю поля.
	Up Direction = iota
	// Down сдвигает плитки к нижнему краю поля.
	Down
	// Left сдвигает плитки к левому краю поля.
	Left
	// Right сдвигает плитки к правому краю поля.
	Right
)
