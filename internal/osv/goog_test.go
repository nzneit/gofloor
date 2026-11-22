package osv

import (
	"net/http"
	"testing"
)

func TestCRC32COf(t *testing.T) {
	const md5 = "md5=MfFOSP/yaezRHngoAOrqSA=="
	tests := []struct {
		name   string
		fields []string
		sum    uint32
		found  bool
		err    string // the error's whole text; "" for none
	}{
		{"no field", nil, 0, false, ""},
		{"one field", []string{"crc32c=iskPoA=="}, 0x8ac90fa0, true, ""},
		{"two fields, crc32c first", []string{"crc32c=bi7J2Q==", "md5=LZ/HZT418qBEEz3u8Mxh8Q=="}, 0x6e2ec9d9, true, ""},
		{"two fields, md5 first", []string{md5, "crc32c=iskPoA=="}, 0x8ac90fa0, true, ""},
		{"one field, two parts", []string{"crc32c=iskPoA==," + md5}, 0x8ac90fa0, true, ""},
		{"one field, two parts and a space", []string{"crc32c=iskPoA==, " + md5}, 0x8ac90fa0, true, ""},
		{"the name in capitals is another part", []string{"CRC32C=iskPoA=="}, 0, false, ""},
		{"two that agree", []string{"crc32c=iskPoA==", "crc32c=iskPoA=="}, 0x8ac90fa0, true, ""},
		{"md5 only", []string{md5}, 0, false, ""},
		{"not base64", []string{"crc32c=!!notbase64!!"}, 0, false, `x-goog-hash part "crc32c=!!notbase64!!" is not 4 bytes of standard base64`},
		{"three bytes", []string{"crc32c=AAAA"}, 0, false, `x-goog-hash part "crc32c=AAAA" is not 4 bytes of standard base64`},
		{"empty", []string{"crc32c="}, 0, false, `x-goog-hash part "crc32c=" is not 4 bytes of standard base64`},
		{"no padding", []string{"crc32c=iskPoA"}, 0, false, `x-goog-hash part "crc32c=iskPoA" is not 4 bytes of standard base64`},
		{"two that disagree", []string{"crc32c=iskPoA==", "crc32c=bi7J2Q=="}, 0, false, "x-goog-hash holds two different crc32c values"},
	}
	for _, tt := range tests {
		h := http.Header{}
		for _, f := range tt.fields {
			h.Add("x-goog-hash", f)
		}
		sum, found, err := crc32cOf(h)
		text := ""
		if err != nil {
			text = err.Error()
		}
		if sum != tt.sum || found != tt.found || text != tt.err {
			t.Errorf("%s: crc32cOf = %08x, %v, %q; want %08x, %v, %q", tt.name, sum, found, text, tt.sum, tt.found, tt.err)
		}
	}
}
