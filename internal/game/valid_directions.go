package game

func (b Board) ValidDirections() ([]Direction, error) {
	out := []Direction{}

	for i := range 4 {
		direction := Direction(i)
		_, _, changed, err := b.Shift(direction)
		if err != nil {
			return []Direction{}, err
		}

		if changed {
			out = append(out, direction)
		}
	}

	return out, nil
}
