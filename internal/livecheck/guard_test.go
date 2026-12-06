package livecheck

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// The privacy guard. It reads the personal values from the raw lines of the
// real journals and searches the checkout and the branch's commit messages
// for each of them. It reports the place of a hit, never the value nor the
// line the value stood on. A hit stops the cycle for the owner: no agent may
// edit anything to clear it, because no agent can see what matched.

// personalKeys names, for each event that holds one, the keys of a line
// whose values are personal. They are read from the raw line, not through
// journal's decoders, so that the guard covers lines no decoder reads yet.
var personalKeys = map[string][]string{
	"Commander":       {"Name", "FID"},
	"NewCommander":    {"Name", "FID"},
	"LoadGame":        {"Commander", "FID", "ShipName", "ShipIdent"},
	"Loadout":         {"ShipName", "ShipIdent"},
	"SetUserShipName": {"UserShipName", "UserShipId"},
}

// storedShipLists are the lists of a StoredShips line whose entries each
// hold a ship's own name under the key Name.
var storedShipLists = []string{"ShipsHere", "ShipsRemote"}

// minValueLen is the shortest value, in characters, the guard searches for.
// A shorter one would match too much to mean anything; it is counted.
const minValueLen = 3

// valueSet collects the distinct personal values, ignoring case, since a
// match ignores case too.
type valueSet map[string]string

// add keeps a value, trimmed of spaces; an empty one is not a value.
func (s valueSet) add(v string) {
	v = strings.TrimSpace(v)
	if v == "" {
		return
	}
	s[strings.ToLower(v)] = v
}

// list returns the values in a stable order.
func (s valueSet) list() []string {
	out := make([]string, 0, len(s))
	for _, v := range s {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

// byteOrderMark is the UTF-8 byte-order mark a journal file may start with.
var byteOrderMark = []byte{0xEF, 0xBB, 0xBF}

// addValues reads the personal values of a journal file's raw lines into s.
// A line that is not a JSON object is skipped, and so is a key whose value
// is not a string.
func addValues(s valueSet, data []byte) {
	data = bytes.TrimPrefix(data, byteOrderMark)
	for line := range bytes.SplitSeq(data, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(line, &fields) != nil {
			continue
		}
		var event string
		if json.Unmarshal(fields["event"], &event) != nil {
			continue
		}
		for _, key := range personalKeys[event] {
			s.add(stringOf(fields[key]))
		}
		if event != "StoredShips" {
			continue
		}
		for _, list := range storedShipLists {
			var ships []map[string]json.RawMessage
			if json.Unmarshal(fields[list], &ships) != nil {
				continue
			}
			for _, ship := range ships {
				s.add(stringOf(ship["Name"]))
			}
		}
	}
}

// stringOf returns the JSON string raw holds, or "" when it holds none.
func stringOf(raw json.RawMessage) string {
	var v string
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return ""
	}
	return v
}

// guardResult is what one run of the guard found, in counts and places.
type guardResult struct {
	Values   int      // distinct values, the too short ones included
	TooShort int      // values shorter than minValueLen, not searched for
	Files    int      // files of the checkout searched
	Commits  int      // commit messages searched
	Hits     []string // where a value was found: "path:line" or "commit <short hash>"
}

// String is the one line the guard logs. It holds counts only.
func (r guardResult) String() string {
	return fmt.Sprintf("guard: values=%d too_short=%d files=%d commits=%d hits=%d",
		r.Values, r.TooShort, r.Files, r.Commits, len(r.Hits))
}

// runGuard searches the checkout that holds the folder start, and the
// messages of the commits on HEAD that are not on base, for each value. It
// runs git at the root of the checkout, whatever folder start is: from a
// package's folder, the same listing would cover that folder alone.
//
// The values are never in its result nor in its error.
func runGuard(ctx context.Context, start, base string, values []string) (guardResult, error) {
	var res guardResult
	res.Values = len(values)
	var finders []*regexp.Regexp
	for _, v := range values {
		if utf8.RuneCountInString(v) < minValueLen {
			res.TooShort++
			continue
		}
		finders = append(finders, regexp.MustCompile("(?i)"+regexp.QuoteMeta(v)))
	}

	out, err := git(ctx, start, "rev-parse", "--show-toplevel")
	if err != nil {
		return res, err
	}
	root := strings.TrimSpace(string(out))
	modPath, err := modulePath(root)
	if err != nil {
		return res, err
	}
	blanks := newBlanker(modPath)

	out, err = git(ctx, root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return res, err
	}
	seen := map[string]bool{}
	for rel := range strings.SplitSeq(string(out), "\x00") {
		if rel == "" || seen[rel] {
			continue
		}
		seen[rel] = true
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if errors.Is(err, fs.ErrNotExist) {
			continue // in the index, deleted from the tree
		}
		if err != nil {
			return res, fmt.Errorf("guard: %s cannot be read", rel)
		}
		res.Files++
		text := blanks.file(string(data))
		for _, line := range hitLines(text, finders) {
			res.Hits = append(res.Hits, rel+":"+strconv.Itoa(line))
		}
	}

	out, err = git(ctx, root, "log", "--format=%x01%h%x00%B", base+"..HEAD")
	if err != nil {
		return res, err
	}
	for entry := range strings.SplitSeq(string(out), "\x01") {
		hash, msg, ok := strings.Cut(entry, "\x00")
		if !ok {
			continue
		}
		res.Commits++
		if len(hitLines(blanks.message(msg), finders)) > 0 {
			res.Hits = append(res.Hits, "commit "+strings.TrimSpace(hash))
		}
	}
	return res, nil
}

// git runs git in dir and returns what it printed. Its error says which git
// command failed and what git said on stderr, which names no journal value.
func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("guard: git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// modulePath returns the module path go.mod at root declares.
func modulePath(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", errors.New("guard: go.mod cannot be read at the root of the checkout")
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[0] == "module" {
			return strings.Trim(f[1], `"`), nil
		}
	}
	return "", errors.New("guard: go.mod declares no module")
}

// blanker blanks, before a search, what is already public in the
// repository's own address and in every commit's author field: a value that
// coincided with part of one would otherwise match in every import line and
// wherever a document names the account.
type blanker struct {
	rules []blankRule // applied in order
}

// blankRule is one thing a blanker blanks: what re matches with no edge
// character directly before or after it.
type blankRule struct {
	re   *regexp.Regexp
	edge func(rune) bool
}

// newBlanker returns the blanker for a module path. It blanks, in this
// order: the module path, wherever it appears; any address under the
// module's owner on GitHub, as github.com/<owner>/... and as
// <owner>/<repository>; and the owner's name standing alone, as one whole
// token. Each is matched in any case. The owner is the second part of the
// module path, so the guard's code never types it, and only the whole name
// is blanked: one word of it standing apart from the rest is still searched
// for.
func newBlanker(modPath string) blanker {
	b := blanker{rules: []blankRule{
		{regexp.MustCompile("(?i)" + regexp.QuoteMeta(modPath)), noEdge},
	}}
	parts := strings.Split(modPath, "/")
	if len(parts) < 2 || parts[1] == "" {
		return b
	}
	owner := regexp.QuoteMeta(parts[1])
	b.rules = append(b.rules,
		blankRule{regexp.MustCompile(`(?i)github\.com/` + owner + `(?:/[\w.~-]+)*`), isTokenChar},
		blankRule{regexp.MustCompile(`(?i)` + owner + `/[\w.~-]+`), isTokenChar},
		blankRule{regexp.MustCompile(`(?i)` + owner), isTokenChar},
	)
	return b
}

// file blanks the public addresses of a file's text. Each blanked byte
// becomes a space, so places and line numbers do not move.
func (b blanker) file(text string) string {
	buf := []byte(text)
	for _, rule := range b.rules {
		for _, m := range findWhole(string(buf), rule.re, rule.edge) {
			for j := m[0]; j < m[1]; j++ {
				buf[j] = ' '
			}
		}
	}
	return string(buf)
}

// authorTrailers start the lines of a commit message that name an author.
var authorTrailers = []string{"co-authored-by:", "signed-off-by:"}

// message blanks the public addresses of a commit message, and its lines
// that name an author.
func (b blanker) message(msg string) string {
	lines := strings.Split(msg, "\n")
	for i, line := range lines {
		lower := strings.ToLower(strings.TrimSpace(line))
		for _, tr := range authorTrailers {
			if strings.HasPrefix(lower, tr) {
				lines[i] = ""
			}
		}
	}
	return b.file(strings.Join(lines, "\n"))
}

// hitLines returns the numbers of the lines of text on which any finder
// matches a whole value, each once, in order.
func hitLines(text string, finders []*regexp.Regexp) []int {
	var lines []int
	for _, re := range finders {
		for _, m := range findWhole(text, re, isLetterOrDigit) {
			lines = append(lines, 1+strings.Count(text[:m[0]], "\n"))
		}
	}
	slices.Sort(lines)
	return slices.Compact(lines)
}

// findWhole returns the places in s where re matches with no edge character
// directly before or after the match. A match that fails that test does not
// hide a later one that starts inside it.
func findWhole(s string, re *regexp.Regexp, edge func(rune) bool) [][2]int {
	var out [][2]int
	for pos := 0; pos < len(s); {
		loc := re.FindStringIndex(s[pos:])
		if loc == nil || loc[0] == loc[1] {
			break
		}
		start, end := pos+loc[0], pos+loc[1]
		before, _ := utf8.DecodeLastRuneInString(s[:start])
		after, _ := utf8.DecodeRuneInString(s[end:])
		if (start == 0 || !edge(before)) && (end == len(s) || !edge(after)) {
			out = append(out, [2]int{start, end})
			pos = end
			continue
		}
		_, size := utf8.DecodeRuneInString(s[start:])
		pos = start + size
	}
	return out
}

// noEdge is the edge of what is blanked wherever it appears.
func noEdge(rune) bool { return false }

// isLetterOrDigit is the edge of a value: a match has no letter or digit
// directly before or after it.
func isLetterOrDigit(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// isTokenChar is the edge of a whole token of a GitHub address: a letter, a
// digit, a hyphen or an underscore. So an owner name that is one part of a
// longer name is not blanked.
func isTokenChar(r rune) bool {
	return isLetterOrDigit(r) || r == '-' || r == '_'
}

// TestGuard reads the personal values from the real journals and checks
// that none of them is in a file of the checkout that git does not ignore,
// nor in the message of a commit on the branch that is not on origin/main.
// It logs one line of counts and reports each hit by its place only. It
// passes only when there is no hit.
//
// A hit stops the cycle for the owner. Do not edit, delete or rewrite
// anything to clear it.
func TestGuard(t *testing.T) {
	dir := journalFolder(t)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	values := valueSet{}
	read, unreadable := 0, 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "Journal") || !strings.HasSuffix(name, ".log") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			unreadable++
			continue
		}
		read++
		addValues(values, data)
	}
	if unreadable > 0 {
		t.Errorf("%d journal files could not be read, so their values were not searched for", unreadable)
	}
	if read == 0 {
		t.Fatal("no journal file was read")
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("the test's folder: %v", err)
	}
	res, err := runGuard(t.Context(), wd, "origin/main", values.list())
	if err != nil {
		t.Fatal(err)
	}
	t.Log(res)
	if res.Values == 0 {
		t.Error("no personal value was read from the journals, so the guard proved nothing")
	}
	for _, place := range res.Hits {
		t.Errorf("a personal value from the journals is at %s; this stops the cycle for the owner", place)
	}
}
