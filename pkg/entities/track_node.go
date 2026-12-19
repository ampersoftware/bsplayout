package entities

func newTrackNode(point TrackPoint) trackNode {
	return trackNode{point: point, next: -1}
}

// trackNode is a path_track while the chains are put together.
type trackNode struct {
	point TrackPoint
	// next is the index of the node this one targets, or -1.
	next int
	// isNext is set when some other node targets this one.
	isNext bool
}
