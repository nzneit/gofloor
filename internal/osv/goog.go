package osv

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// crc32cOf is the CRC-32C that an answer's x-goog-hash fields give, from every
// part named exactly crc32c (6.4, lines 720 to 723). found false and err nil:
// none is given; err set: one cannot be used, or two disagree.
func crc32cOf(h http.Header) (sum uint32, found bool, err error) {
	for _, field := range h.Values("x-goog-hash") {
		for _, part := range strings.Split(field, ",") {
			part = strings.TrimSpace(part)
			name, value, _ := strings.Cut(part, "=")
			if name != "crc32c" {
				continue
			}
			b, err := base64.StdEncoding.DecodeString(value)
			if err != nil || len(b) != 4 {
				return 0, false, fmt.Errorf("x-goog-hash part %q is not 4 bytes of standard base64", part)
			}
			v := binary.BigEndian.Uint32(b)
			if found && v != sum {
				return 0, false, errors.New("x-goog-hash holds two different crc32c values")
			}
			sum, found = v, true
		}
	}
	return sum, found, nil
}
