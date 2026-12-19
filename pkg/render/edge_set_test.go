package render

import "testing"

func TestEdgeSet_TraceFollowsLinesBetweenJunctions(t *testing.T) {
	e := newEdgeSet(4, 4)
	// A vertical border right of pixels (0,0)..(0,2), and a horizontal one
	// below pixels (1,1)..(2,1) that meets it.
	for y := range 3 {
		e.addBetween(0, y, false)
	}
	e.addBetween(1, 1, true)
	e.addBetween(2, 1, true)
	// The first line through the junction makes it a plain corner for the
	// next one, so the three borders become two lines.
	lines := e.trace()
	if len(lines) != 2 {
		t.Fatalf("trace() = %v", lines)
	}
	total := 0
	for _, l := range lines {
		total += len(l) - 1
	}
	if total != 5 {
		t.Errorf("trace() covers %d borders, want 5", total)
	}
	if lines2 := e.trace(); len(lines2) != 0 {
		t.Errorf("trace() did not consume the set: %v", lines2)
	}
}

func TestEdgeSet_TraceFindsClosedLoops(t *testing.T) {
	e := newEdgeSet(3, 3)
	// The outline of pixel (1,1).
	e.addBetween(0, 1, false)
	e.addBetween(1, 1, false)
	e.addBetween(1, 0, true)
	e.addBetween(1, 1, true)
	lines := e.trace()
	if len(lines) != 1 || len(lines[0]) != 5 || lines[0][0] != lines[0][4] {
		t.Errorf("trace() = %v, want one closed square", lines)
	}
}

func TestEdgeSet_HasIsFalseOffTheLattice(t *testing.T) {
	e := newEdgeSet(1, 1)
	if e.has(0, 0, 2) || e.has(0, 0, 3) || e.degree(5, 5) != 0 {
		t.Error("a border outside the lattice is set")
	}
}
