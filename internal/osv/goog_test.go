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
		bad    bool
	}{
		{"no field", nil, 0, false, false},
		{"one field", []string{"crc32c=iskPoA=="}, 0x8ac90fa0, true, false},
		{"two fields, crc32c first", []string{"crc32c=bi7J2Q==", "md5=LZ/HZT418qBEEz3u8Mxh8Q=="}, 0x6e2ec9d9, true, false},
		{"two fields, md5 first", []string{md5, "crc32c=iskPoA=="}, 0x8ac90fa0, true, false},
		{"one field, two parts", []string{"crc32c=iskPoA==," + md5}, 0x8ac90fa0, true, false},
		{"one field, two parts and a space", []string{"crc32c=iskPoA==, " + md5}, 0x8ac90fa0, true, false},
		{"the name in capitals is another part", []string{"CRC32C=iskPoA=="}, 0, false, false},
		{"two that agree", []string{"crc32c=iskPoA==", "crc32c=iskPoA=="}, 0x8ac90fa0, true, false},
		{"md5 only", []string{md5}, 0, false, false},
		{"not base64", []string{"crc32c=!!notbase64!!"}, 0, false, true},
		{"three bytes", []string{"crc32c=AAAA"}, 0, false, true},
		{"empty", []string{"crc32c="}, 0, false, true},
		{"no padding", []string{"crc32c=iskPoA"}, 0, false, true},
		{"two that disagree", []string{"crc32c=iskPoA==", "crc32c=bi7J2Q=="}, 0, false, true},
	}
	for _, tt := range tests {
		h := http.Header{}
		for _, f := range tt.fields {
			h.Add("x-goog-hash", f)
		}
		sum, found, err := crc32cOf(h)
		if sum != tt.sum || found != tt.found || (err != nil) != tt.bad {
			t.Errorf("%s: crc32cOf = %08x, %v, %v", tt.name, sum, found, err)
		}
	}
}
