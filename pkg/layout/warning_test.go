package layout

import "testing"

func TestWarning_NewWarningFormatsTheMessage(t *testing.T) {
	if w := newWarning("x", 3, "%d of %s", 3, "them"); w != (Warning{Code: "x", Message: "3 of them", Count: 3}) {
		t.Errorf("newWarning() = %+v", w)
	}
}
