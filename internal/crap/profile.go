package crap

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

// block is one block of a profile merged over its lines: its span as the
// profile gives it, its number of statements, and whether any of its lines has a
// count above 0 (only whether it ran is read, 6.2).
type block struct {
	from, to position
	stmts    int
	ran      bool
}

// profile is a profile's blocks by the name it writes for their file, a
// package's import path, a slash and the file's base name; each block once, in
// the order of its first line.
type profile map[string][]block

// readProfile reads a profile as a stream, one line at a time, and merges a
// block's lines by its name and span. Errors (6.2, 1 and 2; V18): a first line
// that is not "mode: " and a word, a later line that is not a block, one block
// given two numbers of statements; each names the line's number.
func readProfile(r io.Reader) (profile, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	if !sc.Scan() {
		if err := sc.Err(); err != nil {
			return nil, fmt.Errorf("line 1: %w", err)
		}
		return nil, errors.New("line 1: a profile's first line must be its mode line")
	}
	mode, isMode := strings.CutPrefix(sc.Text(), "mode: ")
	if !isMode || mode == "" || strings.ContainsFunc(mode, unicode.IsSpace) {
		return nil, errors.New("line 1: a profile's first line must be its mode line")
	}
	type key struct {
		name     string
		from, to position
	}
	type first struct{ index, line int }
	seen := map[key]first{}
	p := profile{}
	n := 1
	for sc.Scan() {
		n++
		name, b, ok := parseBlockLine(sc.Text())
		if !ok {
			return nil, fmt.Errorf("line %d: not a block of the profile", n)
		}
		k := key{name, b.from, b.to}
		f, found := seen[k]
		if !found {
			seen[k] = first{len(p[name]), n}
			p[name] = append(p[name], b)
			continue
		}
		merged := &p[name][f.index]
		if merged.stmts != b.stmts {
			return nil, fmt.Errorf("line %d: the block %s:%d.%d,%d.%d has %d statements here and %d on line %d",
				n, name, b.from.line, b.from.col, b.to.line, b.to.col, b.stmts, merged.stmts, f.line)
		}
		merged.ran = merged.ran || b.ran
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("line %d: %w", n+1, err)
	}
	return p, nil
}

// parseBlockLine parses one block line read from its end, since a file's name
// can hold spaces and colons (trial 36): the count, the statements, then the
// span after the last colon, "<line>.<col>,<line>.<col>". False for any other
// line.
func parseBlockLine(line string) (name string, b block, ok bool) {
	i := strings.LastIndexByte(line, ' ')
	j := strings.LastIndexByte(line[:max(i, 0)], ' ')
	k := strings.LastIndexByte(line[:max(j, 0)], ':')
	// With fewer than two spaces i or j is -1, so k is searched in "" and is -1:
	// the one check k <= 0 refuses that line as it refuses an empty name.
	if k <= 0 || !digits(line[i+1:]) {
		return "", block{}, false
	}
	from, to, _ := strings.Cut(line[k+1:j], ",")
	fromLine, fromCol, _ := strings.Cut(from, ".")
	toLine, toCol, _ := strings.Cut(to, ".")
	var nums [5]int
	for x, s := range []string{fromLine, fromCol, toLine, toCol, line[j+1 : i]} {
		if nums[x], ok = decimal(s); !ok {
			return "", block{}, false
		}
	}
	ran := strings.Trim(line[i+1:], "0") != ""
	return line[:k], block{position{nums[0], nums[1]}, position{nums[2], nums[3]}, nums[4], ran}, true
}

// digits reports whether s is decimal digits alone, at least one.
func digits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// decimal gives s as a number when s is decimal digits alone that fit an int.
func decimal(s string) (int, bool) {
	if !digits(s) {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}
