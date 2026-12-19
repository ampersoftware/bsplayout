package entities

func newTrack(payload bool, team string, points []TrackPoint) Track {
	return Track{Payload: payload, Team: team, Points: points}
}

// Track is a chain of path_track entities in travel order.
type Track struct {
	// Payload is set when a team_train_watcher drives along the track.
	Payload bool
	// Team is the team that pushes, where the map says so.
	Team   string
	Points []TrackPoint
}
