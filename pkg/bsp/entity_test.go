package bsp

import "testing"

func TestEntity_GetMatchesKeysCaseInsensitivelyAndTakesTheFirst(t *testing.T) {
	e := newEntity([]KeyValue{newKeyValue("ClassName", "Func_Door"), newKeyValue("classname", "other"), newKeyValue("targetname", "gate")})
	if e.Get("CLASSNAME") != "Func_Door" || e.Get("missing") != "" {
		t.Errorf("Get() = %q, %q", e.Get("CLASSNAME"), e.Get("missing"))
	}
	if e.ClassName() != "func_door" || e.Name() != "gate" {
		t.Errorf("ClassName(), Name() = %q, %q", e.ClassName(), e.Name())
	}
}

func TestEntity_NumbersFallBackWhenMalformed(t *testing.T) {
	e := newEntity([]KeyValue{
		newKeyValue("a", " 12.7 "), newKeyValue("b", "x"), newKeyValue("c", "NaN"), newKeyValue("d", "1e300"), newKeyValue("e", "-3"),
	})
	for key, want := range map[string]int{"a": 12, "b": 5, "c": 5, "d": 5, "e": -3, "missing": 5} {
		if got := e.Int(key, 5); got != want {
			t.Errorf("Int(%q) = %d, want %d", key, got, want)
		}
	}
	if got := e.Float("a", 0); got != 12.7 {
		t.Errorf("Float(a) = %g", got)
	}
	if got := e.Float("c", 1.5); got != 1.5 {
		t.Errorf("Float(c) = %g", got)
	}
}

func TestEntity_VecReadsThreeValidNumbers(t *testing.T) {
	e := newEntity([]KeyValue{
		newKeyValue("ok", "1 -2 3.5"), newKeyValue("short", "1 2"), newKeyValue("text", "1 b 3"), newKeyValue("far", "1e9 0 0"),
	})
	if v, ok := e.Vec("ok"); !ok || v != (Vec3{1, -2, 3.5}) {
		t.Errorf("Vec(ok) = %v, %t", v, ok)
	}
	for _, key := range []string{"short", "text", "far", "missing"} {
		if v, ok := e.Vec(key); ok || v != (Vec3{}) {
			t.Errorf("Vec(%q) = %v, %t, want nothing", key, v, ok)
		}
	}
}

func TestEntity_ModelIndexReadsBrushModels(t *testing.T) {
	for model, want := range map[string]int{"*12": 12, "*0": 0, "*-1": -1, "*x": -1, "models/a.mdl": -1, "": -1} {
		if got := newEntity([]KeyValue{newKeyValue("model", model)}).ModelIndex(); got != want {
			t.Errorf("ModelIndex(%q) = %d, want %d", model, got, want)
		}
	}
}
