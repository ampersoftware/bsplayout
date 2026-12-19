package entities

import "testing"

func TestTeamNames_NameMapsTF2TeamNumbers(t *testing.T) {
	for number, want := range map[int]string{0: Neutral, 1: Neutral, 2: Red, 3: Blue, 4: Neutral} {
		if got := newTeamNames().name(number); got != want {
			t.Errorf("name(%d) = %q, want %q", number, got, want)
		}
	}
}
