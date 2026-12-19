package walk

import "testing"

func TestNewGrid_CoversTheScene(t *testing.T) {
	g := NewGrid(scene(t, []box{ground}), 16)
	if g.Width() != 64 || g.Height() != 32 || g.Cell() != 16 {
		t.Errorf("NewGrid() = %dx%d of %g", g.Width(), g.Height(), g.Cell())
	}
}

func TestDefaultMoves_IsTheCrouchJump(t *testing.T) {
	if DefaultMoves().Jump != 72 {
		t.Errorf("Jump = %g", DefaultMoves().Jump)
	}
}
