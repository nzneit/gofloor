package repo

import (
	"reflect"
	"testing"
)

func TestParseGoMod(t *testing.T) {
	tests := []struct {
		name, in string
		want     GoMod
	}{
		{"canonical", "module example.com/m\n\ngo 1.26.0\n\ntoolchain go1.27.3\n",
			GoMod{Module: "example.com/m", Go: "1.26.0", Toolchain: "go1.27.3"}},
		{"written by hand",
			"module \"example.com/q\" // the path\r\n\r\n// a comment\r\ngo 1.27\r\nrequire (\r\n\texample.com/a v1.0.0 // indirect\r\n)\r\n" +
				"ignore (\r\n\t./gen\r\n\t`node_modules` // any depth\r\n)\r\nignore ./tmp\r\n",
			GoMod{Module: "example.com/q", Go: "1.27", Ignore: []string{"./gen", "node_modules", "./tmp"}}},
		{"default", "module m\ngo 1.26.0\ntoolchain default\n", GoMod{Module: "m", Go: "1.26.0", Toolchain: "default"}},
		{"forms judged later", "module m\ngo 1.27rc2\ntoolchain go1.27.3-custom\n",
			GoMod{Module: "m", Go: "1.27rc2", Toolchain: "go1.27.3-custom"}},
		{"no go line", "module m\n", GoMod{Module: "m"}},
	}
	for _, tt := range tests {
		got, err := ParseGoMod([]byte(tt.in))
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: ParseGoMod = %+v, %v; want %+v", tt.name, got, err, tt.want)
		}
	}
	for _, bad := range []string{
		"module m\ngo 1.26.0\ngo 1.27.0\n",
		"module m\nignore (\n\t./a\n",
		"module \"example.com/m\n",
		"module m\ngo\n",
	} {
		if _, err := ParseGoMod([]byte(bad)); err == nil {
			t.Errorf("ParseGoMod(%q) gave no error", bad)
		}
	}
}
