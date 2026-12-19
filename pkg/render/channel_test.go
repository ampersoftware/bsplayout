package render

import "testing"

func TestChannel_ByteRoundsAndClamps(t *testing.T) {
	for v, want := range map[channel]uint8{-5: 0, 0: 0, 1.4: 1, 1.5: 2, 254.6: 255, 900: 255} {
		if got := v.byte(); got != want {
			t.Errorf("channel(%g).byte() = %d, want %d", v, got, want)
		}
	}
}
