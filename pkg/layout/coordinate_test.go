package layout

import (
	"math"
	"testing"
)

func TestCoordinate_RoundedKeepsThreeDecimalsAndNoNegativeZero(t *testing.T) {
	if got := coordinate(1.23456).rounded(); got != 1.235 {
		t.Errorf("rounded() = %g", got)
	}
	if got := coordinate(-0.0001).rounded(); math.Signbit(got) {
		t.Error("rounded() kept a negative zero")
	}
}
