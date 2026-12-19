package bsp

import (
	"strings"
	"testing"
)

func TestEntityParser_ReadsBlocksOfKeyValues(t *testing.T) {
	got, err := newEntityParser([]byte("{\n\"classname\" \"worldspawn\"\n}\r\n{\t\"a\" \"1\" \"a\" \"2\" }\x00garbage")).parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ClassName() != "worldspawn" || len(got[1].Keys) != 2 || got[1].Keys[1] != newKeyValue("a", "2") {
		t.Errorf("parse() = %+v", got)
	}
}

func TestEntityParser_RejectsBrokenSyntax(t *testing.T) {
	for text, want := range map[string]string{
		`{ {`:           "nested block",
		`}`:             "unexpected end",
		`{ "key" }`:     "unexpected end",
		`{ "key`:        "unterminated string",
		`"key" "value"`: "outside a block",
		`{ x }`:         "unexpected byte",
		`{ "a" "b"`:     "unterminated block",
	} {
		if _, err := newEntityParser([]byte(text)).parse(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: parse() = %v, want %q", text, err, want)
		}
	}
}

func FuzzEntityParser(f *testing.F) {
	f.Add([]byte("{\n\"classname\" \"worldspawn\"\n}\n\x00"))
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = newEntityParser(data).parse() })
}
