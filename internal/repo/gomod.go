package repo

import (
	"fmt"
	"strconv"
	"strings"
)

// GoMod is the lines of a go.mod that gofloor reads, as written: Go such as
// "1.26.0", Toolchain such as "go1.27.3" or "default", each empty when its line
// is absent; Ignore holds each ignore path in file order.
type GoMod struct {
	Module, Go, Toolchain string
	Ignore                []string
}

// ParseGoMod reads the module, go, toolchain and ignore lines, single or in
// blocks, with comments, quoted values and CRLF; other lines are skipped.
// Errors: a repeated module, go or toolchain line; such a line without exactly
// one value; a block left open; a ) with no open block; a block opened by a
// verb other than one that opens one; a quote left open; a quoted value that
// cannot be unquoted.
func ParseGoMod(data []byte) (GoMod, error) {
	var gm GoMod
	seen := map[string]bool{}
	block, blockLine := "", 0 // the verb of the open block and the line that opened it
	for i, line := range strings.Split(string(data), "\n") {
		n := i + 1
		tokens, err := lineTokens(strings.TrimSuffix(line, "\r"))
		if err != nil {
			return GoMod{}, fmt.Errorf("line %d: %w", n, err)
		}
		if len(tokens) == 0 {
			continue
		}
		verb, values := tokens[0], tokens[1:]
		switch {
		case block != "" && len(tokens) == 1 && tokens[0] == ")":
			block = ""
			continue
		case block != "":
			verb, values = block, tokens
		default:
			if opened, ok := opensBlock(tokens); ok {
				// Only these verbs open a block, as go mod edit -json reads
				// them; the go command refuses "go (" and the like.
				if !blockVerbs[opened] {
					return GoMod{}, fmt.Errorf("line %d: the verb %s does not open a block", n, opened)
				}
				block, blockLine = opened, n
				continue
			}
			if tokens[0] == ")" {
				return GoMod{}, fmt.Errorf("line %d: a ) with no open block", n)
			}
		}
		switch verb {
		case "module", "go", "toolchain":
			if seen[verb] {
				return GoMod{}, fmt.Errorf("line %d: repeated %s line", n, verb)
			}
			seen[verb] = true
			if len(values) != 1 {
				return GoMod{}, fmt.Errorf("line %d: the %s line must have exactly one value", n, verb)
			}
			switch verb {
			case "module":
				gm.Module = values[0]
			case "go":
				gm.Go = values[0]
			case "toolchain":
				gm.Toolchain = values[0]
			}
		case "ignore":
			gm.Ignore = append(gm.Ignore, values...)
		}
	}
	if block != "" {
		return GoMod{}, fmt.Errorf("line %d: the %s block is not closed", blockLine, block)
	}
	return gm, nil
}

// blockVerbs are the go.mod verbs that open a block, as go mod edit -json reads
// them.
var blockVerbs = map[string]bool{
	"require": true, "replace": true, "exclude": true,
	"retract": true, "ignore": true, "tool": true, "godebug": true,
}

// opensBlock reports whether the tokens of one go.mod line open a block,
// "<verb> (" or "<verb>(" as the Go command reads both, and the block's verb.
func opensBlock(tokens []string) (verb string, ok bool) {
	switch {
	case len(tokens) == 2 && tokens[1] == "(":
		return tokens[0], true
	case len(tokens) == 1 && len(tokens[0]) > 1 && strings.HasSuffix(tokens[0], "("):
		return strings.TrimSuffix(tokens[0], "("), true
	}
	return "", false
}

// RequireLine returns the number of the first line of the go.mod text data
// that requires the module path, single or in a block; 0 when there is none or
// the text cannot be tokenized. Only for printing (P8).
func RequireLine(data []byte, path string) int {
	return firstLine(data, "require", func(values []string) bool {
		return len(values) > 0 && values[0] == path
	})
}

// ReplaceLine returns the number of the first replace line whose left side is
// path with version, or path alone when version is ""; 0 as for RequireLine.
func ReplaceLine(data []byte, path, version string) int {
	return firstLine(data, "replace", func(values []string) bool {
		switch {
		case len(values) < 2 || values[0] != path:
			return false
		case version == "":
			return values[1] == "=>"
		}
		return values[1] == version
	})
}

// firstLine returns the number of the first line of the go.mod text data whose
// verb, single or as the verb of its block, is verb and whose values match;
// 0 when there is none or a line of the text cannot be tokenized.
func firstLine(data []byte, verb string, match func(values []string) bool) int {
	found := 0
	block := "" // the verb of the open block
	for i, line := range strings.Split(string(data), "\n") {
		tokens, err := lineTokens(strings.TrimSuffix(line, "\r"))
		if err != nil {
			return 0
		}
		if len(tokens) == 0 || found != 0 {
			continue
		}
		v, values := tokens[0], tokens[1:]
		switch {
		case block != "" && len(tokens) == 1 && tokens[0] == ")":
			block = ""
			continue
		case block != "":
			v, values = block, tokens
		default:
			if opened, ok := opensBlock(tokens); ok {
				block = opened
				continue
			}
		}
		if v == verb && match(values) {
			found = i + 1
		}
	}
	return found
}

// lineTokens splits one line, without its line ending, into tokens separated
// by spaces and tabs, up to a // that is not inside quotes. A token that begins
// with a double quote is unquoted up to its closing quote, and one that begins
// with a backquote is taken up to the next backquote.
func lineTokens(line string) ([]string, error) {
	var tokens []string
	for i := 0; i < len(line); {
		switch c := line[i]; {
		case c == ' ' || c == '\t':
			i++
		case strings.HasPrefix(line[i:], "//"):
			return tokens, nil
		case c == '"':
			end := closingQuote(line, i)
			if end < 0 {
				return nil, fmt.Errorf("the quote at column %d is not closed", i+1)
			}
			s, err := strconv.Unquote(line[i : end+1])
			if err != nil {
				return nil, fmt.Errorf("the quoted value %s cannot be read", line[i:end+1])
			}
			tokens = append(tokens, s)
			i = end + 1
		case c == '`':
			end := strings.IndexByte(line[i+1:], '`')
			if end < 0 {
				return nil, fmt.Errorf("the backquote at column %d is not closed", i+1)
			}
			tokens = append(tokens, line[i+1:i+1+end])
			i += end + 2
		default:
			start := i
			for i < len(line) && line[i] != ' ' && line[i] != '\t' && !strings.HasPrefix(line[i:], "//") {
				i++
			}
			tokens = append(tokens, line[start:i])
		}
	}
	return tokens, nil
}

// closingQuote returns the index of the double quote that closes the one at
// line[open], passing over backslash escapes; -1 when there is none.
func closingQuote(line string, open int) int {
	for i := open + 1; i < len(line); i++ {
		switch line[i] {
		case '\\':
			i++
		case '"':
			return i
		}
	}
	return -1
}
