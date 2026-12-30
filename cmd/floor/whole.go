package main

import (
	"debug/buildinfo"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"errors"
	"os"
	"runtime/debug"
)

// readFloor returns the build record of the program file. The error says why
// file cannot be read as a whole Go program yet: another Go command may still
// be writing it, and then it is a beginning of the whole one.
func readFloor(file string) (*debug.BuildInfo, error) {
	info, err := buildinfo.ReadFile(file)
	if err != nil {
		return nil, err
	}
	// The record alone does not prove the file whole: that of a program for
	// macOS on arm64 can be read while the code signature at its end is missing.
	// A system that kills such a floor at its start would leave exit code 0 and
	// no Result line, since go tool of Go 1.26 gives 0 for a tool that a signal
	// ends.
	if err := whole(file); err != nil {
		return nil, err
	}
	return info, nil
}

// whole returns nil when the program file is as long as its own headers say: no
// section or segment that they name ends after the file does. A file that the Go
// command is still writing is a beginning of the whole one, and is refused. So
// is a file that none of debug/elf, debug/macho and debug/pe opens. Whether the
// file is a Go program is readFloor's to say.
func whole(file string) error {
	// The size is read before the headers, so that a file which grows
	// meanwhile is called short and never whole.
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	for _, end := range []func(string) (uint64, error){elfEnd, machoEnd, peEnd} {
		if n, err := end(file); err == nil && uint64(info.Size()) >= n {
			return nil
		}
	}
	return errors.New(file + " is shorter than its own headers say")
}

// elfEnd is where the last section or segment of the ELF program file ends.
func elfEnd(file string) (uint64, error) {
	f, err := elf.Open(file)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	end := uint64(0)
	for _, p := range f.Progs {
		end = max(end, p.Off+p.Filesz)
	}
	for _, s := range f.Sections {
		if s.Type != elf.SHT_NOBITS {
			end = max(end, s.Offset+s.FileSize)
		}
	}
	return end, nil
}

// machoEnd is where the last segment of the Mach-O program file ends.
func machoEnd(file string) (uint64, error) {
	f, err := macho.Open(file)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	end := uint64(0)
	for _, l := range f.Loads {
		if s, ok := l.(*macho.Segment); ok {
			end = max(end, s.Offset+s.Filesz)
		}
	}
	return end, nil
}

// peEnd is where the last section of the PE program file ends.
func peEnd(file string) (uint64, error) {
	f, err := pe.Open(file)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	end := uint64(0)
	for _, s := range f.Sections {
		end = max(end, uint64(s.Offset)+uint64(s.Size))
	}
	return end, nil
}
