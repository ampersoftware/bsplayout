package support

import (
	"slices"
	"sync/atomic"
	"testing"
)

func TestParallel_RunsEveryIndexOnce(t *testing.T) {
	const n = 1000
	seen := make([]int32, n)
	var workers atomic.Int32
	Parallel(n, func() func(int) {
		workers.Add(1)
		return func(i int) { atomic.AddInt32(&seen[i], 1) }
	})
	if slices.ContainsFunc(seen, func(c int32) bool { return c != 1 }) {
		t.Error("an index was skipped or run twice")
	}
	if workers.Load() < 1 {
		t.Error("no worker was set up")
	}
}

func TestParallel_DoesNothingForNoWork(t *testing.T) {
	Parallel(0, func() func(int) {
		t.Error("a worker was set up for no work")
		return func(int) {}
	})
}

func TestParallel_RaisesAPanicInTheCaller(t *testing.T) {
	defer func() {
		if r := recover(); r != "boom" {
			t.Errorf("recovered %v, want boom", r)
		}
	}()
	Parallel(100, func() func(int) {
		return func(i int) {
			if i == 50 {
				panic("boom")
			}
		}
	})
	t.Error("Parallel() returned")
}
