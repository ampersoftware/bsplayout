package entities

func newTeamNames() teamNames {
	return teamNames{}
}

// teamNames turns TF2 team numbers into names.
type teamNames struct{}

// name returns the team of a TeamNum, from TF_TEAM_RED and TF_TEAM_BLUE in
// game/shared/tf/tf_shareddefs.h.
func (teamNames) name(number int) string {
	switch number {
	case 2:
		return Red
	case 3:
		return Blue
	}

	return Neutral
}
