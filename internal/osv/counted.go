package osv

import "encoding/json"

// counted is one field of a record as the record gives it: raw its value, n
// the number of the record's keys that encoding/json matched to the field, so
// that a key given twice is told from one given once (P13).
type counted struct {
	raw json.RawMessage
	n   int
}

// UnmarshalJSON keeps a copy of b, the value of one more key matched to the
// field; encoding/json calls it for null too.
func (c *counted) UnmarshalJSON(b []byte) error {
	c.raw = append(json.RawMessage(nil), b...)
	c.n++
	return nil
}
