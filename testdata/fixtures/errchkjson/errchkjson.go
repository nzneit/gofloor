package errchkjson

import "encoding/json"

// Encode returns v as JSON.
func Encode(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
