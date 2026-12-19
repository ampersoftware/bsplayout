package bsp

func newKeyValue(key, value string) KeyValue {
	return KeyValue{Key: key, Value: value}
}

// KeyValue is one entity key.
type KeyValue struct{ Key, Value string }
