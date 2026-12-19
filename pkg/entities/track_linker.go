package entities

import (
	"fmt"
	"strings"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

// maxLinkedPoints is the number of linked_pathtrack_N keys of a
// team_train_watcher, from game/server/tf/train_watcher.h.
const maxLinkedPoints = 8

func newTrackLinker(file bsp.File) *trackLinker {
	return &trackLinker{file: file, byName: make(map[string]int), teams: newTeamNames()}
}

// trackLinker links the path_track entities of a map into chains.
type trackLinker struct {
	file   bsp.File
	teams  teamNames
	nodes  []trackNode
	byName map[string]int
	used   []bool
}

// link returns the tracks. Payload tracks come first.
func (l *trackLinker) link() []Track {
	var targets []string
	for _, e := range l.file.Entities() {
		if e.ClassName() != "path_track" {
			continue
		}
		pos, ok := e.Vec("origin")
		if !ok {
			continue
		}
		// Names are case-insensitive, and the engine uses the first match.
		name := strings.ToLower(e.Name())
		if _, taken := l.byName[name]; !taken && name != "" {
			l.byName[name] = len(l.nodes)
		}
		l.nodes = append(l.nodes, newTrackNode(newTrackPoint(e.Name(), pos)))
		targets = append(targets, strings.ToLower(e.Get("target")))
	}
	for i, target := range targets {
		if n, ok := l.byName[target]; ok && n != i {
			l.nodes[i].next = n
			l.nodes[n].isNext = true
		}
	}

	var out []Track
	l.used = make([]bool, len(l.nodes))
	for _, e := range l.file.Entities() {
		if e.ClassName() != "team_train_watcher" {
			continue
		}
		for i := 1; i <= maxLinkedPoints; i++ {
			cp := e.Get(fmt.Sprintf("linked_cp_%d", i))
			if n, ok := l.byName[strings.ToLower(e.Get(fmt.Sprintf("linked_pathtrack_%d", i)))]; ok && cp != "" {
				l.nodes[n].point.ControlPoint = cp
			}
		}
		start, ok := l.byName[strings.ToLower(e.Get("start_node"))]
		if !ok || l.used[start] {
			continue
		}
		goal, ok := l.byName[strings.ToLower(e.Get("goal_node"))]
		if !ok {
			goal = -1
		}
		out = append(out, newTrack(true, l.teams.name(e.Int("TeamNum", 0)), l.walk(start, goal)))
	}

	// The second pass picks up closed loops, which have no first node.
	for _, loops := range []bool{false, true} {
		for i := range l.nodes {
			if l.used[i] || (l.nodes[i].isNext && !loops) {
				continue
			}
			if points := l.walk(i, -1); len(points) > 1 {
				out = append(out, newTrack(false, Neutral, points))
			}
		}
	}

	return out
}

// walk follows the chain up to and including the first used node, so that a
// branch visibly joins the track it merges into.
func (l *trackLinker) walk(start, goal int) []TrackPoint {
	var points []TrackPoint
	for i := start; i >= 0; i = l.nodes[i].next {
		points = append(points, l.nodes[i].point)
		if l.used[i] || i == goal {
			l.used[i] = true

			break
		}
		l.used[i] = true
	}

	return points
}
