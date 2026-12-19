package layout

import "fmt"

func newWarning(code string, count int, format string, args ...any) Warning {
	return Warning{Code: code, Message: fmt.Sprintf(format, args...), Count: count}
}

// Warning is something the reader of the layout should know.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Count is the number of things affected, where that makes sense.
	Count int `json:"count,omitempty"`
}
