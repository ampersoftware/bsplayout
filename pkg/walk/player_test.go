package walk

import "testing"

func TestPlayer_MovesReachTheCrouchJump(t *testing.T) {
	if m := (Player{Jump: 50}).Moves(); m.Jump != 50 {
		t.Errorf("Moves() = %+v", m)
	}
}
