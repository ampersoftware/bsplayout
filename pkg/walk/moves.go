package walk

func newMoves(jump float64) Moves {
	return Moves{Jump: jump}
}

// Moves limits how far up a player can get from one floor to the next.
type Moves struct {
	// Jump is the highest ledge a crouch-jump reaches. It covers steps too.
	Jump float64
}
