package bsp

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func TestRecord_ReadsLittleEndianFields(t *testing.T) {
	r := record(make([]byte, 16))
	binary.LittleEndian.PutUint16(r, 0xfffe)
	binary.LittleEndian.PutUint32(r[4:], math.Float32bits(1.5))
	binary.LittleEndian.PutUint32(r[8:], 0xffffffff)
	if r.u16(0) != 0xfffe || r.i16(0) != -2 || r.f32(4) != 1.5 || r.i32(8) != -1 || r.u32(8) != 0xffffffff {
		t.Error("field reads are wrong")
	}
	binary.LittleEndian.PutUint32(r[4:], 0x7fc00000)
	if _, err := r.vec(4); err == nil {
		t.Error("vec() accepted NaN")
	}
}

func TestRecords_SplitsAndNamesTheFailingRecord(t *testing.T) {
	got, err := records([]byte{1, 0, 2, 0}, "pair", 2, func(r record) (uint16, error) { return r.u16(0), nil })
	if err != nil || len(got) != 2 || got[1] != 2 {
		t.Errorf("records() = %v, %v", got, err)
	}
	if _, err = records([]byte{1, 0, 2}, "pair", 2, func(r record) (uint16, error) { return 0, nil }); err == nil || !strings.Contains(err.Error(), "multiple of 2") {
		t.Errorf("records() = %v, want a length error", err)
	}
	_, err = records([]byte{1, 0, 2, 0}, "pair", 2, func(r record) (uint16, error) {
		if r.u16(0) == 2 {
			return 0, ErrMalformed
		}
		return 0, nil
	})
	if err == nil || !strings.Contains(err.Error(), "pair lump: record 1") {
		t.Errorf("records() = %v, want record 1 named", err)
	}
}
