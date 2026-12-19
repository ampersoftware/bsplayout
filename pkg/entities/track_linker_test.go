package entities

import (
	"slices"
	"testing"
)

func TestTrackLinker_FollowsTargetsInAnyOrderAndCase(t *testing.T) {
	track := func(name, target string) []string {
		return []string{"classname", "path_track", "targetname", name, "target", target, "origin", "1 2 3"}
	}
	got := newTrackLinker(parse(t,
		track("c", ""), track("a", "B"), track("b", "c"),
		track("x", "y"), track("y", "x"), track("self", "self"),
		[]string{"classname", "team_train_watcher", "start_node", "a", "goal_node", "c", "linked_pathtrack_1", "b", "linked_cp_1", "cp_1"},
	)).link()
	if len(got) != 2 {
		t.Fatalf("%d tracks: %+v", len(got), got)
	}
	names := func(tr Track) []string {
		var out []string
		for _, p := range tr.Points {
			out = append(out, p.Name)
		}
		return out
	}
	if !got[0].Payload || !slices.Equal(names(got[0]), []string{"a", "b", "c"}) || got[0].Points[1].ControlPoint != "cp_1" {
		t.Errorf("payload track = %+v", got[0])
	}
	if got[1].Payload || !slices.Equal(names(got[1]), []string{"x", "y", "x"}) {
		t.Errorf("loop = %+v", got[1])
	}
}

func TestTrackLinker_StopsAtTheGoalAndJoinsBranches(t *testing.T) {
	track := func(name, target string) []string {
		return []string{"classname", "path_track", "targetname", name, "target", target, "origin", "0 0 0"}
	}
	got := newTrackLinker(parse(t,
		track("a", "b"), track("b", "c"), track("c", "d"), track("d", ""), track("branch", "b"),
		[]string{"classname", "team_train_watcher", "start_node", "a", "goal_node", "c"},
		[]string{"classname", "team_train_watcher", "start_node", "a"},
		[]string{"classname", "team_train_watcher", "start_node", "missing"},
	)).link()
	if len(got) != 2 || len(got[0].Points) != 3 {
		t.Fatalf("link() = %+v", got)
	}
	// The branch ends where it joins b. d, left over after the goal, is a
	// single point and no track.
	if got[1].Points[0].Name != "branch" || got[1].Points[1].Name != "b" || len(got[1].Points) != 2 {
		t.Errorf("branch = %+v", got[1])
	}
}

func TestTrackLinker_SkipsTracksWithoutAPosition(t *testing.T) {
	got := newTrackLinker(parse(t,
		[]string{"classname", "path_track", "targetname", "a", "target", "b"},
		[]string{"classname", "path_track", "targetname", "b", "origin", "0 0 0"},
	)).link()
	if len(got) != 0 {
		t.Errorf("link() = %+v, want no track of one point", got)
	}
}
