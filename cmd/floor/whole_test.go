package main

import (
	"bytes"
	"debug/buildinfo"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/nzneit/gofloor/internal/floortest"
)

// ownFile gives the test's own program file, the floor of the later tests.
func ownFile(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

// ownRecord gives the build record in ownFile.
func ownRecord(t *testing.T) *debug.BuildInfo {
	t.Helper()
	info, err := buildinfo.ReadFile(ownFile(t))
	if err != nil {
		t.Fatal(err)
	}
	return info
}

// TestAFileCutShort: a copy of the test's own program is read when it is whole, and refused at
// seven of the lengths that a Go command which still writes it can leave.
func TestAFileCutShort(t *testing.T) {
	data, err := os.ReadFile(ownFile(t))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "floor"+floortest.ExeSuffix())
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if info, err := readFloor(file); err != nil || info.Path != ownRecord(t).Path {
		t.Fatalf("the whole file: %v, %v", info, err)
	}
	size := int64(len(data))
	for _, missing := range []int64{1, 100, 508, 4096, 50_000, size / 2, size} { // from the longest to the shortest
		if err := os.Truncate(file, size-missing); err != nil {
			t.Fatal(err)
		}
		if _, err := readFloor(file); err == nil {
			t.Errorf("the file with its last %d bytes missing is read as whole", missing)
		}
	}
}

// TestWhole: a file of each of the three formats, whichever the host's is, is whole when its last
// part ends where the file does, and short with one byte less; whole, it is still no Go program, since
// it has no build record. A file of no format, and one that is not there, are refused.
func TestWhole(t *testing.T) {
	const end = 4096
	for name, headers := range map[string][]any{
		"an ELF segment": {
			elf.Header64{
				Ident: [elf.EI_NIDENT]byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT)},
				Type:  uint16(elf.ET_EXEC), Machine: uint16(elf.EM_X86_64), Version: uint32(elf.EV_CURRENT), Phoff: 64, Ehsize: 64, Phentsize: 56, Phnum: 1,
			},
			elf.Prog64{Type: uint32(elf.PT_LOAD), Off: 1024, Filesz: end - 1024},
		},
		"an ELF section, and one that takes no place in the file": {
			elf.Header64{
				Ident: [elf.EI_NIDENT]byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT)},
				Type:  uint16(elf.ET_EXEC), Machine: uint16(elf.EM_X86_64), Version: uint32(elf.EV_CURRENT), Shoff: 64, Ehsize: 64, Shentsize: 64, Shnum: 2,
			},
			elf.Section64{Type: uint32(elf.SHT_PROGBITS), Off: 1024, Size: end - 1024},
			elf.Section64{Type: uint32(elf.SHT_NOBITS), Off: 1024, Size: end},
		},
		"a Mach-O segment": {
			macho.FileHeader{Magic: macho.Magic64, Cpu: macho.CpuArm64, Type: macho.TypeExec, Ncmd: 1, Cmdsz: 72},
			uint32(0),
			macho.Segment64{Cmd: macho.LoadCmdSegment64, Len: 72, Offset: 1024, Filesz: end - 1024},
		},
		"a PE section": {
			pe.FileHeader{Machine: pe.IMAGE_FILE_MACHINE_AMD64, NumberOfSections: 1},
			pe.SectionHeader32{PointerToRawData: 1024, SizeOfRawData: end - 1024},
		},
	} {
		var b bytes.Buffer
		for _, h := range headers {
			if err := binary.Write(&b, binary.LittleEndian, h); err != nil {
				t.Fatal(err)
			}
		}
		file := filepath.Join(t.TempDir(), "program")
		if err := os.WriteFile(file, append(b.Bytes(), make([]byte, end-b.Len())...), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := whole(file); err != nil {
			t.Errorf("%s: the whole file: %v", name, err)
		}
		if _, err := readFloor(file); err == nil {
			t.Errorf("%s: headers alone are read as a Go program", name)
		}
		if err := os.Truncate(file, end-1); err != nil {
			t.Fatal(err)
		}
		if err := whole(file); err == nil || err.Error() != file+" is shorter than its own headers say" {
			t.Errorf("%s: one byte less: %v", name, err)
		}
	}
	text := filepath.Join(t.TempDir(), "text")
	if err := os.WriteFile(text, []byte(strings.Repeat("no program\n", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{text, text + "-not-there"} {
		if whole(file) == nil {
			t.Errorf("%s is whole", file)
		}
	}
}
