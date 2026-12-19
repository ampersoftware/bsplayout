package entities

import (
	"testing"

	"github.com/ampersoftware/bsplayout/pkg/bsp"
)

func TestObject_TextCopiesOnlyKeysThatAreSet(t *testing.T) {
	o := newObject("x", "", Neutral)
	e := bsp.Entity{Keys: []bsp.KeyValue{{Key: "label", Value: "Mid"}, {Key: "empty", Value: ""}}}
	o.text(e, "label", "label")
	o.text(e, "empty", "empty")
	o.text(e, "missing", "missing")
	if len(o.Properties) != 1 || o.Properties["label"] != "Mid" {
		t.Errorf("Properties = %v", o.Properties)
	}
}
