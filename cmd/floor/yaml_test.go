package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The proofs are read by a small reader of the YAML they are written in. gofloor has no YAML
// parser: none is in the standard library, and a dependency would join the module graph of every
// adopter. So the reader knows one way of writing a file and fails on every other way of writing
// that it knows: a block mapping, a block sequence, a plain text, a text in quotes that closes on
// its line, a list or a mapping in brackets or in braces that closes on its line, and a block
// scalar, "|" or ">", with no indentation indicator. A line written another way is named, the
// first eight of a file and a count of the others; it does not come into the tree, and the test
// fails on it.

// The kinds of a node. A nil node is a key with no value, or an item that is a dash alone.
const (
	aScalar = iota + 1
	aSequence
	aMapping
)

// node is a node of a workflow's text as the reader holds it.
type node struct {
	kind int
	line int // the line where the node begins, from 1
	// text is a scalar's text on its first line. For a text in quotes it is "" when the quotes
	// hold an escape: the reader does not decode one.
	text string
	over bool // a plain text: whether it runs over more lines than its first
	// escaped is true of a text in quotes that holds an escape: the reader does not decode one,
	// so its text is "".
	escaped bool
	// quoted is true of a text in quotes, an empty one among them: as a value, item gives it as the
	// text in quotes, "" for the empty one, and not as nothing.
	quoted bool
	// block is true of a block scalar, "|" or ">": its content is not read; the reader holds
	// only whether its value is empty, as the parsers of YAML read it.
	block bool
	empty bool
	pairs []pair  // a mapping: its entries, in the order they stand
	items []*node // a sequence: its items, in the order they stand
}

// pair is an entry of a mapping: its key, its value, and what stands after the colon on the line
// of the key, to the line's end. In a mapping in braces nothing of the kind stands: there the
// value is compared by its text, which is why braces is true.
type pair struct {
	key    *node
	value  *node
	rest   string
	braces bool
}

// named gives the entries of the mapping n whose key's text is key, and none when n is no mapping.
// An entry whose key is nothing is no entry of the kind.
func (n *node) named(key string) []pair {
	var found []pair
	if n != nil && n.kind == aMapping {
		for _, p := range n.pairs {
			if p.key != nil && p.key.text == key {
				found = append(found, p)
			}
		}
	}
	return found
}

// word gives the text of the scalar n when the scalar stands on one line and its quotes hold no
// escape, and "" otherwise.
func (n *node) word() string {
	if n == nil || n.kind != aScalar || n.over {
		return ""
	}
	return n.text
}

// reader reads the lines of a workflow's text.
type reader struct {
	lines []string // the text's lines, without their line ends
	next  int      // the first line not read yet, from 0
	// under is the indentation of a line not read: the lines of that indentation or deeper that
	// follow it are passed over in silence, until a line stands shallower; -1 when no line not
	// read stands open.
	under int
	count int      // how many lines were noted not read
	bad   []string // for the first lines not read: their number, the reason, and the line
}

// shown is how many lines not read are named; the lines after them are counted.
const shown = 8

// readYAML gives the root of text and the lines the reader could not read: each as "line: why:
// the line", the first eight of them, and at the end a count of those not named. The root is nil
// when nothing is written. A byte order mark that begins the text is not read.
func readYAML(text string) (root *node, unreadable []string) {
	r := &reader{lines: linesOf(strings.TrimPrefix(text, "\ufeff")), under: -1}
	if bad := r.notYAML(); len(bad) > 0 {
		return nil, bad // a byte that is not UTF-8, or a character YAML's printable set refuses
	}
	r.opener() // a document may open with "---" before its first line
	root = r.block(0)
	r.closer() // and close with "..." after its last
	for n := r.next; n < len(r.lines); n++ {
		body := strings.TrimRight(r.lines[n], " ")
		if strings.TrimLeft(body, " ") == "" || strings.HasPrefix(strings.TrimLeft(body, " "), "#") {
			continue
		}
		r.unreadable(n, "a line that stands where no key and no item begin")
	}
	if left := r.count - shown; left > 0 {
		r.bad = append(r.bad, fmt.Sprintf("%d lines more are not read", left))
	}
	return root, r.bad
}

// opener passes over the document marker "---" when it stands before the first line that is not
// blank or a comment, at the start of the line and followed by nothing or by a comment.
func (r *reader) opener() {
	for r.next < len(r.lines) {
		body := strings.TrimRight(r.lines[r.next], " ")
		switch {
		case strings.TrimLeft(body, " ") == "", strings.HasPrefix(strings.TrimLeft(body, " "), "#"):
		case marker(body) == "---":
			r.next++
			return
		default:
			return
		}
		r.next++
	}
}

// closer passes over the document marker "..." when it stands on the first line after the
// document that is not blank or a comment, at the start of the line and followed by nothing or by
// a comment.
func (r *reader) closer() {
	for n := r.next; n < len(r.lines); n++ {
		body := strings.TrimRight(r.lines[n], " ")
		if strings.TrimLeft(body, " ") == "" || strings.HasPrefix(strings.TrimLeft(body, " "), "#") {
			continue
		}
		if marker(body) == "..." {
			r.next = n + 1
		}
		return
	}
}

// marker gives the document marker that begins body at the start of its line, "---" or "...",
// when nothing follows it or a space and a comment do, and "" when none does. body carries no
// space at its end.
func marker(body string) string {
	if !strings.HasPrefix(body, "---") && !strings.HasPrefix(body, "...") {
		return ""
	}
	after := body[3:]
	if after == "" || strings.HasPrefix(after, " #") {
		return body[:3]
	}
	return ""
}

// linesOf gives the lines of text as the parsers of YAML cut them: at LF, at CR, at CRLF, at NEL,
// at LS and at PS. The line break that ends the text is no line: no empty line follows the last
// one. (The empty text is one line, which is empty.)
func linesOf(text string) []string {
	var lines []string
	for start, i := 0, 0; ; {
		if i >= len(text) {
			if start < len(text) || len(lines) == 0 {
				return append(lines, text[start:])
			}
			return lines
		}
		c, width := utf8.DecodeRuneInString(text[i:])
		switch {
		case c == '\r' && i+1 < len(text) && text[i+1] == '\n':
			lines, i = append(lines, text[start:i]), i+2
		case c == '\r' || c == '\n' || c == '\u0085' || c == '\u2028' || c == '\u2029':
			lines, i = append(lines, text[start:i]), i+width
		default:
			i += width
			continue
		}
		start = i
	}
}

// unreadable notes the line at n, from 0, as not read, for the reason why. The lines that
// follow it in the block it stands in, at its indentation or deeper, are passed over in silence.
func (r *reader) unreadable(n int, why string) {
	r.count++
	if r.count <= shown {
		r.bad = append(r.bad, fmt.Sprintf("%d: %s: %s", n+1, why, strings.TrimSpace(r.lines[n])))
	}
	body := strings.TrimRight(r.lines[n], " ")
	r.under = len(body) - len(strings.TrimLeft(body, " "))
}

// notYAML gives the lines of the text that the parsers of YAML do not hold: the first line that
// holds a byte sequence that is not UTF-8 (a surrogate written in UTF-8 among them), which is
// named alone, since its bytes are not text; or, when every line is UTF-8, each line that holds a
// character outside YAML's printable set, a comment-only line and the content of a block scalar
// among them. A file that holds one is not read at all.
func (r *reader) notYAML() []string {
	for i, line := range r.lines {
		if !utf8.ValidString(line) {
			return []string{fmt.Sprintf("%d: a byte sequence that is not UTF-8, which YAML refuses",
				i+1)}
		}
	}
	var lines []string
	for i, line := range r.lines {
		if strings.ContainsFunc(line, unreadChar) {
			lines = append(lines, fmt.Sprintf("%d: a character outside YAML's printable set, which "+
				"YAML refuses: %s", i+1, strings.TrimSpace(line)))
		}
	}
	if left := len(lines) - shown; left > 0 {
		lines = append(lines[:shown], fmt.Sprintf("%d lines more are not read", left))
	}
	return lines
}

// unreadChar reports whether c may stand nowhere in a workflow's text: a character outside YAML's
// printable set, the tab excepted, which may stand in a comment and in the content of a block
// scalar. It is asked of every line of the file, a comment-only line and the content of a block
// scalar among them; a file that holds one is not read.
func unreadChar(c rune) bool {
	return (c < 0x20 && c != '\t') || c == 0x7f || (c >= 0x80 && c <= 0x9f) ||
		c == 0xfffe || c == 0xffff
}

// tabOrUnread reports whether c may not stand in a line the reader reads as structure: a tab, and
// every character unreadChar refuses. A tab may stand in a comment-only line and in the content of
// a block scalar, which peek does not read as structure; a character outside the printable set may
// stand nowhere, and notYAML has already refused it.
func tabOrUnread(c rune) bool { return c == '\t' || unreadChar(c) }

// peek gives the next line that may begin a node or continue one: not blank, not a comment, not
// under a line not read, and not after the end of the document. indent is its indentation, body
// its text without the indentation and without the spaces at its end, and n its place from 0; ok
// is false when there is none. A tab anywhere in the line, a comment at its end included, makes it
// unreadable outside the content of a block scalar, and it is passed over. A character outside
// YAML's printable set is refused on every line, a comment-only one and the content of a block
// scalar among them, by notYAML; none is left to refuse here.
func (r *reader) peek() (indent int, body string, n int, ok bool) {
	for r.next < len(r.lines) {
		n = r.next
		body = strings.TrimRight(r.lines[n], " ")
		indent = len(body) - len(strings.TrimLeft(body, " "))
		body = body[indent:]
		if body == "" || body[0] == '#' {
			r.next++
			continue
		}
		if r.under >= 0 {
			if indent >= r.under {
				r.next++
				continue // the line stands in the block of a line not read
			}
			r.under = -1
		}
		if indent == 0 && marker(body) == "..." {
			return 0, "", 0, false // the document ends here
		}
		if strings.ContainsFunc(body, tabOrUnread) {
			r.unreadable(n, "a tab or a character outside YAML's printable set stands in it, "+
				"outside a block scalar")
			r.next++
			continue
		}
		return indent, body, n, true
	}
	return 0, "", 0, false
}

// isDash reports whether body is the dash of a list item, alone or followed by a space.
func isDash(body string) bool { return body == "-" || strings.HasPrefix(body, "- ") }

// block reads the node that begins at the next line when that line is indented at least least. The
// node stands in a block of indentation least - 1: no line that continues its text, or belongs to
// it, may stand there or to its left.
func (r *reader) block(least int) *node {
	indent, body, n, ok := r.peek()
	if !ok || indent < least {
		return nil
	}
	r.next = n + 1
	return r.start(indent, body, n, least-1, true)
}

// sequence reads the block sequence whose first line is n: its dashes stand at indentation s,
// and body is the text of that line from the dash. A line at s that is no dash ends the sequence
// and belongs to what holds it.
func (r *reader) sequence(s int, body string, n int) *node {
	seq := &node{kind: aSequence, line: n + 1}
	for {
		rest := strings.TrimLeft(body[1:], " ")
		r.next = n + 1
		seq.items = append(seq.items, r.item(s, s+len(body)-len(rest), rest, n))
		indent, next, m, ok := r.peek()
		for ok && indent > s {
			r.unreadable(m, "a line indented deeper than the item of the list it follows")
			r.next = m + 1
			indent, next, m, ok = r.peek()
		}
		if !ok || indent < s || !isDash(next) {
			return seq
		}
		body, n = next, m
	}
}

// item reads the item of a list whose dash stands on line n at indentation s. rest is what stands
// after the dash and the spaces after it, at column c; when nothing or a comment does, the item
// stands on the lines after the dash, deeper than it, and is nil when it stands nowhere.
func (r *reader) item(s, c int, rest string, n int) *node {
	if rest == "" || rest[0] == '#' {
		indent, body, m, ok := r.peek()
		if !ok || indent <= s {
			return nil
		}
		r.next = m + 1
		return r.start(indent, body, m, s, true)
	}
	return r.start(c, rest, n, s, true)
}

// start reads the node that begins on line n at column c, with body its text from that column, in
// a block of indentation b: no line that continues the node's text may stand at b or to its left.
// A key may begin there when keyed is true, after a dash or on a line of its own; after the colon
// of a key nothing but a value may.
func (r *reader) start(c int, body string, n, b int, keyed bool) *node {
	if isDash(body) {
		if !keyed {
			r.unreadable(n, "a list that begins on the line of its key, which YAML does not allow")
			return nil
		}
		return r.sequence(c, body, n)
	}
	if keyed && keyedLine(body) {
		key, value, column, ok := r.key(c, body, n)
		if !ok {
			return nil
		}
		return r.mapping(c, key, value, column, n)
	}
	switch body[0] {
	case '|', '>':
		return r.blockScalar(body, n, b)
	case '[', '{':
		return r.flow(body, n)
	case '\'', '"':
		text, rest, escaped, closed := quoted(body)
		if closed {
			r.endOfLine(n, rest)
		} else {
			r.unreadable(n, "a text in quotes that does not close on its line")
		}
		if escaped {
			text = ""
		}
		return &node{kind: aScalar, text: text, escaped: escaped, quoted: true, line: n + 1}
	}
	if why := notPlain(body, c); why != "" {
		r.unreadable(n, why)
		return nil
	}
	text, rest, colon := plain(body)
	if colon {
		r.unreadable(n, "a colon and a space in the value of a key, which makes no mapping")
		return nil
	}
	s := r.plainScalar(text, n, b, strings.HasPrefix(rest, " #"))
	if !s.over && isNull(text) {
		return nil // "~", "null", "Null" or "NULL" on one line is nothing, as YAML reads it
	}
	return s
}

// isNull reports whether a plain text is one YAML reads as nothing.
func isNull(text string) bool {
	return text == "~" || text == "null" || text == "Null" || text == "NULL"
}

// keyedLine reports whether body begins with the key of an entry of a mapping: a plain text that
// a colon ends, or a text in quotes that a colon and a space, or the line's end, follow.
func keyedLine(body string) bool {
	switch body[0] {
	case '[', '{', '|', '>':
		return false // a list, a mapping or a block scalar, which is no key
	case '\'', '"':
		_, rest, _, closed := quoted(body)
		rest = strings.TrimLeft(rest, " ")
		return closed && strings.HasPrefix(rest, ":") && (len(rest) == 1 || rest[1] == ' ')
	}
	_, _, colon := plain(body)
	return colon
}

// notPlain gives why a node or a key cannot begin with body at column c as a plain text, and ""
// when it can. A dash followed by a space is one only in a text in brackets or in braces: in a
// block it is the dash of an item, which is read before this is asked.
func notPlain(body string, c int) string {
	switch body[0] {
	case '?', ':':
		if len(body) == 1 || body[1] == ' ' {
			return "an explicit key"
		}
	case '-':
		if len(body) == 1 || body[1] == ' ' {
			return "a dash where a text begins"
		}
	case '&':
		return "an anchor"
	case '*':
		return "an alias"
	case '!':
		return "a tag"
	case '%', '@', '`':
		return "a character reserved to YAML"
	case ',', ']', '}':
		return "a comma or a closing bracket where a node begins"
	case '|', '>', '[', '{':
		return "a block scalar, a list or a mapping where a key stands"
	}
	if c == 0 && marker(body) != "" {
		return "a document marker: the reader reads one document"
	}
	return ""
}

// plain scans body from its start as a plain text and gives the text, what follows it, and
// whether a colon ends it. A plain text ends at a colon followed by a space or by the line's end,
// at a comment (a "#" after a space), or at the line's end; the spaces at its end are not its.
func plain(body string) (text, rest string, colon bool) {
	end := len(body)
	for i := 0; i < len(body); i++ {
		if body[i] == ':' && (i+1 == len(body) || body[i+1] == ' ') {
			end, colon = i, true
			break
		}
		if body[i] == '#' && i > 0 && body[i-1] == ' ' {
			end = i - 1
			break
		}
	}
	return strings.TrimRight(body[:end], " "), body[end:], colon
}

// afterColon gives what stands after the colon that begins rest, without the spaces before it,
// and the column of its first character. Nothing stands there when a comment does. body is the
// line's text from column c, which rest ends.
func afterColon(c int, body, rest string) (value string, column int) {
	value = strings.TrimLeft(rest[1:], " ")
	if strings.HasPrefix(value, "#") {
		return "", 0
	}
	return value, c + len(body) - len(value)
}

// mapping reads the block mapping whose first key is key on line n: rest is what stands after
// its colon, at column c. The keys of the mapping all stand at indentation m.
func (r *reader) mapping(m int, key *node, rest string, c, n int) *node {
	mp := &node{kind: aMapping, line: n + 1}
	for {
		if len(mp.named(key.text)) > 0 {
			r.unreadable(n, "a key written twice in one mapping")
		}
		mp.pairs = append(mp.pairs, pair{key: key, value: r.value(m, rest, c, n), rest: rest})
		indent, body, k, ok := r.peek()
		for ok && indent > m {
			r.unreadable(k, "a line indented deeper than the entry it follows, where no key begins")
			r.next = k + 1
			indent, body, k, ok = r.peek()
		}
		if !ok || indent < m || isDash(body) {
			return mp
		}
		var next *node
		for next == nil {
			r.next = k + 1
			if next, rest, c, _ = r.key(indent, body, k); next != nil {
				break
			}
			if indent, body, k, ok = r.peek(); !ok || indent < m || isDash(body) {
				return mp
			}
		}
		key, n = next, k
	}
}

// key reads the key that begins body on line n at column c: a plain text or a text in quotes,
// then a colon and a space or the line's end. It gives the key, what stands after the colon, and
// the column of that; ok is false when the line holds no key the reader reads, which is then
// unreadable.
func (r *reader) key(c int, body string, n int) (key *node, value string, column int, ok bool) {
	var rest string
	if body[0] == '\'' || body[0] == '"' {
		var text string
		var escaped, closed bool
		if text, rest, escaped, closed = quoted(body); !closed {
			r.unreadable(n, "a text in quotes that does not close on its line")
			return
		}
		if escaped {
			r.unreadable(n, "a key in quotes with an escape, which the reader does not decode")
			return
		}
		rest = strings.TrimLeft(rest, " ")
		if rest == "" || rest[0] != ':' || (len(rest) > 1 && rest[1] != ' ') {
			r.unreadable(n, "a text in quotes that no colon and a space follow, so it is no key")
			return
		}
		key = &node{kind: aScalar, text: text, quoted: true, line: n + 1}
	} else {
		if why := notPlain(body, c); why != "" {
			r.unreadable(n, why)
			return
		}
		var colon bool
		if _, rest, colon = plain(body); !colon {
			r.unreadable(n, "a line that holds no key where the mapping has one")
			return
		}
		text := strings.TrimRight(body[:len(body)-len(rest)], " ")
		if text == "<<" {
			r.unreadable(n, "a merge key")
			return
		}
		key = &node{kind: aScalar, text: text, line: n + 1}
	}
	value, column = afterColon(c, body, rest)
	return key, value, column, true
}

// value reads the value of the key on line n of a mapping of indentation m: rest is what stands
// after the colon on that line, at column c, and "" when nothing or a comment does. The value
// then stands on the lines after it, deeper than the key, or is a list whose dashes stand at m.
func (r *reader) value(m int, rest string, c, n int) *node {
	if rest != "" {
		return r.start(c, rest, n, m, false)
	}
	indent, body, k, ok := r.peek()
	if !ok || indent < m {
		return nil
	}
	if indent == m {
		if isDash(body) {
			return r.sequence(m, body, k)
		}
		return nil
	}
	r.next = k + 1
	return r.start(indent, body, k, m, true)
}

// plainScalar gives the plain scalar that begins on line n with text, in a block of indentation
// b. Its text continues on the lines after it that are indented deeper than b, as the parsers of
// YAML read it, but not past a comment: when a comment ends the line of text, the text ends with
// the line, and a comment line after it ends it too. A colon and a space on a line that goes on
// making the text makes no mapping: the parsers reject the file, and so does the reader.
func (r *reader) plainScalar(text string, n, b int, commented bool) *node {
	s := &node{kind: aScalar, text: text, line: n + 1}
	for !commented {
		from := r.next // the first line not read yet, comment lines among them
		indent, body, k, ok := r.peek()
		if !ok || indent <= b {
			return s
		}
		if r.commentBefore(from, k) {
			return s
		}
		s.over = true
		r.next = k + 1
		_, rest, colon := plain(body)
		if colon {
			r.unreadable(k, "a colon and a space in a text that runs over lines, which makes no mapping")
		}
		commented = strings.HasPrefix(rest, " #")
	}
	return s
}

// commentBefore reports whether a comment line stands between the line from and the line k;
// peek has passed the lines between them over without saying which were comments.
func (r *reader) commentBefore(from, k int) bool {
	for i := from; i < k; i++ {
		if strings.HasPrefix(strings.TrimLeft(r.lines[i], " "), "#") {
			return true
		}
	}
	return false
}

// blockScalar reads the block scalar whose header is body on line n: "|" or ">" with "+" or "-"
// and a comment at most after a space, in a block of indentation b. Its content is what stands on
// the lines after it that are indented deeper than b, as deep as its first line or deeper. A tab
// is content once the spaces of its line reach the indentation of the content; before that,
// whether the line is blank or holds the content's indentation, the reader does not read it.
// The content is not read: the node says only whether the scalar's value is empty, as the parsers
// read it. It is empty when no line of the content holds a text, unless the chomping is kept
// ("+"), where every line passed over, an empty one at the start of a line among them, is a line
// break of the value. The line break that ends the file is no line: a kept header that is the
// file's last line passes over none, and its value is empty.
func (r *reader) blockScalar(body string, n, b int) *node {
	s := &node{kind: aScalar, line: n + 1, block: true, empty: true}
	i := 1
	keep := false
	if i < len(body) && (body[i] == '+' || body[i] == '-') {
		keep, i = body[i] == '+', i+1
	}
	if i < len(body) && body[i] >= '1' && body[i] <= '9' {
		r.unreadable(n, "a block scalar with an indentation indicator")
		i++
	}
	spaces := 0
	for ; i < len(body) && body[i] == ' '; i++ {
		spaces++
	}
	if i < len(body) && (body[i] != '#' || spaces == 0) {
		r.unreadable(n, "a block scalar whose header holds more than its indicators and a comment")
	}
	depth := -1 // the indentation of the content, once it begins
	passed := 0 // the lines passed over as content, the blank ones among them
	for r.next < len(r.lines) {
		l := r.lines[r.next]
		indent := len(l) - len(strings.TrimLeft(l, " "))
		tab := indent < len(l) && l[indent] == '\t'
		if strings.TrimLeft(l, " \t") == "" {
			if tab && (depth < 0 || indent < depth) {
				r.unreadable(r.next, "a tab on a blank line of a block scalar, before its indentation")
			}
			passed++
			r.next++
			continue
		}
		if tab && (depth < 0 || indent <= b || indent < depth) {
			// Before the content's indentation is known, and where it stands but is not reached,
			// the parsers of YAML refuse a tab, or disagree on it.
			r.unreadable(r.next, "a tab where the indentation of a block scalar's content stands")
			r.next++
			continue
		}
		if indent <= b || (depth >= 0 && indent < depth) {
			break
		}
		if depth < 0 {
			depth = indent // the indentation of the first line of the content, and of no other
		}
		s.empty, passed = false, passed+1
		r.next++
	}
	if keep && passed > 0 {
		s.empty = false // the line breaks of the lines passed over are kept: the value is not empty
	}
	return s
}

// quoted gives the text in quotes that begins body, "'" or '"', without its quotes, and what
// follows it on the line. In single quotes a backslash is a character of the text and two
// apostrophes one apostrophe, which is decoded here; in double quotes a backslash begins an
// escape. escaped is true when the quotes hold an escape, which the reader does not decode;
// closed is false when the text does not close on the line or holds a backslash that YAML does
// not write as an escape in double quotes.
func quoted(body string) (text, rest string, escaped, closed bool) {
	quote := body[0]
	var t strings.Builder
	for i := 1; i < len(body); i++ {
		c := body[i]
		if c == quote {
			if quote == '\'' && i+1 < len(body) && body[i+1] == '\'' {
				t.WriteByte('\'')
				i++
				continue
			}
			return t.String(), body[i+1:], escaped, true
		}
		if c != '\\' || quote == '\'' {
			t.WriteByte(c)
			continue
		}
		e := escape(body[i:])
		if e == nil {
			return "", "", true, false
		}
		i += len(e) - 1
		escaped = true
	}
	return "", "", escaped, false
}

// escape gives the escape that begins s, a backslash and what YAML writes after it in a text in
// double quotes; nil when what follows the backslash is not one, or is a code point that is no
// character: beyond U+10FFFF, or a surrogate, from U+D800 to U+DFFF. (PyYAML refuses the first
// and reads a lone surrogate; the Go parser refuses both. The reader refuses both.)
func escape(s string) []byte {
	if len(s) < 2 {
		return nil
	}
	if strings.ContainsRune("0abtnvfre N_LP\"/\\", rune(s[1])) {
		return []byte(s[:2])
	}
	var width int
	switch s[1] {
	case 'x':
		width = 2
	case 'u':
		width = 4
	case 'U':
		width = 8
	default:
		return nil
	}
	if len(s) < 2+width {
		return nil
	}
	for _, h := range s[2 : 2+width] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", h) {
			return nil
		}
	}
	point, _ := strconv.ParseUint(s[2:2+width], 16, 32)
	if point > 0x10FFFF || (point >= 0xD800 && point <= 0xDFFF) {
		return nil
	}
	return []byte(s[:2+width])
}

// endOfLine reads what follows a scalar on line n: nothing, or spaces and a comment. Anything
// else is unreadable.
func (r *reader) endOfLine(n int, rest string) {
	if rest = strings.TrimLeft(rest, " "); rest != "" && rest[0] != '#' {
		r.unreadable(n, "a text after a scalar on its line")
	}
}

// flow reads the node that begins body on line n with "[" or "{": a list or a mapping on one
// line, followed by nothing or by a comment.
func (r *reader) flow(body string, n int) *node {
	f := &flowText{r: r, s: body, n: n}
	nd := f.node()
	if f.i < len(f.s) && !f.flagged {
		r.endOfLine(n, f.s[f.i:]) // what follows a fault in the text is no second fault
	}
	return nd
}

// flowText scans a text in brackets or in braces on one line.
type flowText struct {
	r       *reader
	s       string // the text, from its "[" or "{"
	i       int    // the place of the next character
	n       int    // the line, from 0
	flagged bool   // whether a line was already noted unreadable: the first reason is the one given
}

// spaces passes over the spaces, and gives whether the text goes on.
func (f *flowText) spaces() bool {
	for f.i < len(f.s) && f.s[f.i] == ' ' {
		f.i++
	}
	if f.i < len(f.s) && f.s[f.i] == '#' {
		f.bad("a comment inside a text in brackets or in braces, which then does not close on its line")
		f.i = len(f.s)
	}
	return f.i < len(f.s)
}

// at reports whether c is the next character that is not a space.
func (f *flowText) at(c byte) bool { return f.spaces() && f.s[f.i] == c }

// bad notes the line unreadable for why, once for a text: what follows a fault in it is no
// second fault.
func (f *flowText) bad(why string) {
	if !f.flagged {
		f.r.unreadable(f.n, why)
		f.flagged = true
	}
}

// node reads one node of the text: a list in brackets, a mapping in braces, a text in quotes or
// a plain text.
func (f *flowText) node() *node {
	if !f.spaces() {
		f.bad("a text in brackets or in braces that does not close on its line")
		return nil
	}
	switch f.s[f.i] {
	case '[':
		f.i++
		seq := &node{kind: aSequence, line: f.n + 1}
		for {
			if !f.spaces() {
				f.bad("a list in brackets that does not close on its line")
				return seq
			}
			if f.s[f.i] == ']' {
				f.i++
				return seq
			}
			seq.items = append(seq.items, f.node())
			if !f.more(']') {
				return seq
			}
		}
	case '{':
		f.i++
		mp := &node{kind: aMapping, line: f.n + 1}
		for {
			if !f.spaces() {
				f.bad("a mapping in braces that does not close on its line")
				return mp
			}
			if f.s[f.i] == '}' {
				f.i++
				return mp
			}
			start := f.i
			key := f.node()
			f.keyInBraces(key, f.s[start:], mp)
			var value *node
			if !f.at(':') {
				f.bad("an entry of a mapping in braces that no colon follows")
			} else {
				f.i++
				plainKey := !strings.ContainsRune("'\"[{", rune(f.s[start]))
				if plainKey && f.i < len(f.s) && !strings.ContainsRune(" ,]}", rune(f.s[f.i])) {
					f.bad("a colon that no space follows after a plain key in braces, which the reader " +
						"does not read")
				} else if f.spaces() && f.s[f.i] != ',' && f.s[f.i] != '}' {
					value = f.node()
				}
			}
			if key != nil { // a key that is nothing is named by keyInBraces, and is no entry
				mp.pairs = append(mp.pairs, pair{key: key, value: value, braces: true})
			}
			if !f.more('}') {
				return mp
			}
		}
	}
	return f.scalar()
}

// keyInBraces notes the line unreadable when key, read from where text begins in a mapping in
// braces, is no key the reader reads: one that is nothing (written "~" or "null"), a node that is
// no text, a text in quotes with an escape, a merge key, or a key the mapping mp holds already.
// A merge key is the plain text "<<", as in a block mapping: in quotes it is a text like another.
func (f *flowText) keyInBraces(key *node, text string, mp *node) {
	switch {
	case key == nil:
		f.bad("a key of a mapping in braces that is nothing")
		return
	case key.kind != aScalar:
		f.bad("a key of a mapping in braces that is no text")
		return
	case text[0] == '\'' || text[0] == '"':
		if _, _, escaped, _ := quoted(text); escaped {
			f.bad("a key in quotes with an escape, which the reader does not decode")
			return
		}
	case key.text == "<<":
		f.bad("a merge key")
		return
	}
	if len(mp.named(key.text)) > 0 {
		f.bad("a key written twice in one mapping")
	}
}

// more reports whether a comma follows, so that another entry comes after it. The closing
// bracket ending ends the list or the mapping; anything else is unreadable.
func (f *flowText) more(ending byte) bool {
	if !f.spaces() {
		f.bad("a text in brackets or in braces that does not close on its line")
		return false
	}
	switch f.s[f.i] {
	case ',':
		f.i++
		return true
	case ending:
		f.i++
	default:
		f.bad("a character where a comma or a closing bracket of the text stands")
	}
	return false
}

// plainInFlow reports whether the character at i of a text in brackets or in braces goes on
// making a plain text: a plain text there runs on past spaces, and the reader ends it at a comma,
// at a question mark, at a bracket or a brace, at a colon, or at a comment. The parsers of YAML
// end it at each of these but the colon, which they keep inside a text when no space follows it;
// so a text with a colon in it is not read, since what follows the colon stands where the reader
// expects a comma or a closing bracket.
func plainInFlow(s string, i int) bool {
	if strings.ContainsRune(",?[]{}:", rune(s[i])) {
		return false
	}
	return s[i] != '#' || s[i-1] != ' '
}

// scalar reads a text in quotes or a plain text.
func (f *flowText) scalar() *node {
	if c := f.s[f.i]; c == '\'' || c == '"' {
		text, rest, escaped, closed := quoted(f.s[f.i:])
		if !closed {
			f.bad("a text in quotes that does not close on its line")
			f.i = len(f.s)
			return nil
		}
		f.i = len(f.s) - len(rest)
		if escaped {
			text = ""
		}
		return &node{kind: aScalar, text: text, escaped: escaped, quoted: true, line: f.n + 1}
	}
	if why := notPlain(f.s[f.i:], f.i); why != "" {
		f.bad(why)
		f.i++
		return nil
	}
	end := f.i
	for end < len(f.s) && plainInFlow(f.s, end) {
		end++
	}
	text := strings.TrimRight(f.s[f.i:end], " ")
	f.i = end
	if text == "" {
		f.bad("an entry of a list or of a mapping in brackets or in braces that is empty")
	}
	if isNull(text) {
		return nil // as YAML reads it
	}
	return &node{kind: aScalar, text: text, line: f.n + 1}
}
