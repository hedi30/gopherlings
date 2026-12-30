package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// This file turns raw go tool output into something a beginner can read:
// where the problem is, the line itself, and what the message means.
// Whatever it cannot parse is shown unchanged, never dropped.

const (
	maxProblems = 5 // compile and vet problems shown at once
	maxMessages = 3 // failure messages shown per test
	maxPrinted  = 15
)

// ---------- small helpers ----------

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func explain(text string) string {
	if text == "" {
		return ""
	}
	return "    " + c(yellow, "→ "+text) + "\n"
}

// sourceLine shows one line of a file, with a caret under col (1-based, in
// bytes, as the go tools count; 0 means no caret).
func sourceLine(file string, line, col int) string {
	data, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	if line < 1 || line > len(lines) {
		return ""
	}
	src := strings.TrimRight(lines[line-1], " \t\r")
	code := strings.TrimLeft(src, " \t")
	cut := len(src) - len(code)
	num := strconv.Itoa(line)
	out := "    " + c(dim, num+" │ ") + strings.ReplaceAll(code, "\t", " ") + "\n"
	if at := col - 1 - cut; col > 0 && at >= 0 && at <= len(code) {
		pad := strings.Repeat(" ", len(num)+3+len([]rune(code[:at])))
		out += "    " + pad + c(red, "^") + "\n"
	}
	return out
}

// ---------- compile errors and go vet ----------

type problem struct {
	file      string // relative to root
	line, col int
	msg       string
	extra     []string // indented follow-up lines, such as have/want signatures
}

var problemRE = regexp.MustCompile(`^(?:vet: )?(?:\./)?((?:exercises|solutions)/.+?\.go):(\d+)(?::(\d+))?: (.*)$`)

func parseProblems(out string) []problem {
	var ps []problem
	for l := range strings.Lines(out) {
		l = strings.TrimRight(l, "\r\n")
		if m := problemRE.FindStringSubmatch(l); m != nil {
			line, _ := strconv.Atoi(m[2])
			col, _ := strconv.Atoi(m[3])
			ps = append(ps, problem{file: m[1], line: line, col: col, msg: m[4]})
		} else if len(ps) > 0 && strings.HasPrefix(l, "\t") {
			last := &ps[len(ps)-1]
			last.extra = append(last.extra, strings.TrimSpace(l))
		}
	}
	return ps
}

// reportProblems lists compile errors, or go vet findings if compile is false.
func reportProblems(e Exercise, out string, compile bool) string {
	ps := parseProblems(out)
	if len(ps) == 0 {
		return out
	}
	var b strings.Builder
	explained := map[string]bool{}
	for i, p := range ps {
		if i == maxProblems {
			fmt.Fprintf(&b, "  %s\n", c(dim, fmt.Sprintf("... and %d more. Fix these first.", len(ps)-i)))
			break
		}
		fmt.Fprintf(&b, "  %s\n", c(bold, fmt.Sprintf("%s, line %d", filepath.Base(p.file), p.line)))
		b.WriteString(sourceLine(filepath.Join(root, p.file), p.line, p.col))
		fmt.Fprintf(&b, "    %s\n", c(red, p.msg))
		for _, x := range p.extra {
			fmt.Fprintf(&b, "      %s\n", c(red, x))
		}
		if m := meaning(p.msg); !explained[m] {
			explained[m] = true
			b.WriteString(explain(m))
		}
		if strings.HasSuffix(p.file, "_test.go") && !e.EditableTests {
			b.WriteString(explain("This line is in the test file. Leave it alone: change your code so this line works."))
		}
		b.WriteString("\n")
	}
	if compile && len(ps) > 1 {
		b.WriteString("  " + c(dim, "Start with the first one: fixing it often fixes others too.") + "\n")
	}
	return b.String()
}

// meanings explains common messages. The first match wins; $1, $2 are the
// submatches. They say what is wrong, not how this exercise is solved.
var meanings = []struct {
	re   *regexp.Regexp
	text string
}{
	// Compiler.
	{regexp.MustCompile(`^undefined: (\w+)\.(\w+)$`), "Package $1 has no exported $2. Only names that start with a capital letter are visible outside their package."},
	{regexp.MustCompile(`^undefined: (\S+)$`), "Go does not know \"$1\". It was never declared, is misspelled, or needs an import."},
	{regexp.MustCompile(`^declared and not used: (\S+)`), "$1 is created but never used. Go does not allow unused variables."},
	{regexp.MustCompile(`^(".*") imported and not used`), "The import $1 is never used. Go does not allow unused imports."},
	{regexp.MustCompile(`invalid operation: (.+) \(mismatched types (.+) and (.+)\)`), "The two sides have different types: $2 and $3. Go never converts for you."},
	{regexp.MustCompile(`does not implement (\S+) \(missing method (\w+)\)`), "To count as $1, the type needs a method called $2."},
	{regexp.MustCompile(`does not implement (\S+) \(method (\w+) has pointer receiver\)`), "$2 is defined on the pointer type, so only a pointer counts as $1."},
	{regexp.MustCompile(`does not implement (\S+) \(wrong type for method (\w+)\)`), "The method $2 exists, but its parameters or results are not the ones $1 asks for."},
	{regexp.MustCompile(`need type assertion`), "Go only knows the interface type here, not the concrete type inside it."},
	{regexp.MustCompile(`^cannot use .* as (.+?) value in `), "This has the wrong type: a $1 is needed here."},
	{regexp.MustCompile(`^cannot assign to .*neither addressable nor a map index`), "This can't be changed: constants and the bytes of a string are read-only."},
	{regexp.MustCompile(`^too many return values`), "The function returns more values than its signature (the func line) promises."},
	{regexp.MustCompile(`^not enough return values`), "The function returns fewer values than its signature (the func line) promises."},
	{regexp.MustCompile(`^missing return`), "The function can reach its end without returning a value."},
	{regexp.MustCompile(`^(not enough|too many) arguments in call to (\S+)`), "$2 is called with a different number of arguments than its func line accepts."},
	{regexp.MustCompile(`^assignment mismatch: (.+) but (.+) returns? (.+)$`), "The left side has $1, but the right side gives $3."},
	{regexp.MustCompile(`^no new variables on left side of :=`), ":= declares new variables, but everything on the left already exists."},
	{regexp.MustCompile(`is not used$`), "The result of this expression is thrown away."},
	{regexp.MustCompile(`^\S+ undefined \(type (\S+) has no field or method (\w+), but does have (?:field|method) (\w+)\)`), "$1 has no $2, but it has $3. Upper and lower case matter."},
	{regexp.MustCompile(`undefined \(type (\S+) has no field or method (\w+)\)`), "$1 has nothing called $2 yet."},
	{regexp.MustCompile(`^mixture of field:value and value elements`), "Either name every field in the literal or none of them."},
	{regexp.MustCompile(`^too many values in struct literal`), "The literal has more values than the struct has fields."},
	{regexp.MustCompile(`\(non-numeric type (\*\S+)\)`), "This is a pointer (an address), not the number it points to."},
	{regexp.MustCompile(`^invalid map key type`), "Map keys must be comparable with ==. Slices, maps and functions are not, nor are structs that contain them."},
	{regexp.MustCompile(`incomparable types in type set`), "The constraint allows types that can't be compared with ==."},
	{regexp.MustCompile(`^impossible type assertion`), "That type can never be inside this interface: it lacks the methods the interface needs."},
	{regexp.MustCompile(`^cannot use generic type (\S+)\[.*without instantiation`), "$1 is generic, so it needs its type parameter in square brackets."},
	{regexp.MustCompile(`does not satisfy (\S+)`), "The type does not meet the constraint $1."},
	{regexp.MustCompile(`^(continue|break) not in for statement|^(continue|break) is not in a loop`), "This only works inside a for loop."},
	{regexp.MustCompile(`is not in std`), "Go looked in the standard library. Packages of this module need their full import path."},
	{regexp.MustCompile(`^syntax error`), "Go could not read the code here. Look for a missing or extra bracket, comma or quote, here or one line up."},
	// go vet.
	{regexp.MustCompile(`has unknown verb`), "Printf does not know this % verb."},
	{regexp.MustCompile(`possible Printf formatting directive`), "Println prints % verbs as they are. Only the Printf family fills them in."},
	{regexp.MustCompile(`format (%\S+) has arg (.+) of wrong type (\S+)`), "$1 does not fit $2, which is of type $3."},
	{regexp.MustCompile(`format .* reads arg|call needs .* but has`), "The number of % verbs and the number of values differ."},
	{regexp.MustCompile(`causes recursive .*String method call`), "String() formats itself, which calls String() again, forever."},
	{regexp.MustCompile(`^unreachable code`), "The code can never get here: nothing above it lets the program continue."},
	{regexp.MustCompile(`yields a string of one rune`), "string(65) is \"A\", not \"65\": it turns a character code into a character."},
	{regexp.MustCompile(`(passes lock by value|copies lock value)`), "This copies the struct together with its mutex, and a copied mutex protects nothing."},
	{regexp.MustCompile(`WaitGroup\.Add called from inside new goroutine`), "Wait may run before this goroutine starts, so it would not wait for it."},
	{regexp.MustCompile(`not compatible with reflect\.StructTag\.Get`), "The struct tag is malformed. The exact form is `key:\"value\"`, without spaces."},
	{regexp.MustCompile(`has json tag but is not exported`), "encoding/json only sees fields that start with a capital letter."},
	{regexp.MustCompile(`passes non-pointer as second argument`), "Without a pointer, the function only gets a copy and can't fill in your variable."},
	{regexp.MustCompile(`slog.*should be a string or a slog\.Attr`), "slog arguments come in pairs: a key, then its value."},
}

func meaning(msg string) string {
	for _, m := range meanings {
		if loc := m.re.FindStringSubmatchIndex(msg); loc != nil {
			return string(m.re.ExpandString(nil, m.text, msg, loc))
		}
	}
	return ""
}

// ---------- wrong output ----------

func reportOutput(want, got string) string {
	if strings.TrimSpace(got) == "" {
		got = ""
	}
	w := strings.Split(normalize(want), "\n")
	g := strings.Split(normalize(got), "\n")
	var b strings.Builder
	for i := range max(len(w), len(g)) {
		wl, gl := c(dim, "(nothing: this line should not be here)"), c(dim, "(nothing: this line is missing)")
		if i < len(w) && i < len(g) && w[i] == g[i] {
			fmt.Fprintf(&b, "  %s        %s\n", c(green, "✓"), c(dim, w[i]))
			continue
		}
		note := ""
		if i < len(w) && i < len(g) {
			switch {
			case strings.Join(strings.Fields(w[i]), "") == strings.Join(strings.Fields(g[i]), ""):
				note = "Only the spaces differ."
			case strings.EqualFold(w[i], g[i]):
				note = "Only upper and lower case differ."
			}
		}
		if i < len(w) {
			wl = c(green, w[i])
		}
		if i < len(g) && got != "" {
			gl = c(red, g[i])
		}
		fmt.Fprintf(&b, "  %s %s %s\n", c(red, "✗"), c(dim, "got "), "  "+gl)
		fmt.Fprintf(&b, "    %s %s\n", c(dim, "want"), "  "+wl)
		b.WriteString(explain(note))
	}
	return b.String()
}

// ---------- crashes ----------

var (
	crashRE = regexp.MustCompile(`(?m)^(panic|fatal error): (.*)$`)
	frameRE = regexp.MustCompile(`^\s+(.+\.go):(\d+)(?: \+0x[0-9a-f]+)?$`)
)

// firstFrame finds the first stack frame that is in the exercise's own files.
// It matches on the end of the path, because on macOS the same directory can
// have two names (/tmp and /private/tmp).
func firstFrame(e Exercise, trace string) (file string, line int) {
	for l := range strings.Lines(trace) {
		m := frameRE.FindStringSubmatch(strings.TrimRight(l, "\r\n"))
		if m == nil {
			continue
		}
		for _, base := range []string{"exercises", "solutions"} {
			rel := filepath.Join(base, e.Name) + "/"
			if i := strings.LastIndex(m[1], "/"+rel); i >= 0 {
				n, _ := strconv.Atoi(m[2])
				return m[1][i+1:], n
			}
		}
	}
	return "", 0
}

func frameLines(file string, line int) string {
	if file == "" {
		return ""
	}
	return fmt.Sprintf("  %s\n", c(bold, fmt.Sprintf("%s, line %d", filepath.Base(file), line))) +
		sourceLine(filepath.Join(root, file), line, 0)
}

var crashMeanings = []struct{ part, text string }{
	{"index out of range", "That index does not exist. Valid ones go from 0 to len-1, and an empty slice has none."},
	{"slice bounds out of range", "The slice expression asks for more than there is."},
	{"assignment to entry in nil map", "The map was declared but never created, so it can't store anything."},
	{"nil pointer dereference", "Something here is nil: a pointer, interface or function that was never set."},
	{"integer divide by zero", "Dividing an integer by 0 panics."},
	{"interface conversion", "The interface holds a different type than the type assertion asks for."},
	{"all goroutines are asleep", "Every goroutine is waiting for another one, so nothing can ever continue."},
	{"close of closed channel", "A channel can be closed only once."},
	{"send on closed channel", "Something still sends after the channel was closed."},
	{"negative WaitGroup counter", "Done was called more often than Add."},
	{"concurrent map", "Two goroutines use the same map at the same time."},
	{"test timed out", "The test never finished: a loop that never ends, or something that waits forever."},
	{"stack overflow", "A function keeps calling itself and never stops."},
	{"TODO", "This part is not written yet."},
}

// reportCrash describes the first panic or fatal error in out. The text before
// it is returned as well, since it holds whatever was printed until then.
func reportCrash(e Exercise, out string) (before, report string, ok bool) {
	loc := crashRE.FindStringSubmatchIndex(out)
	if loc == nil {
		return out, "", false
	}
	msg := out[loc[4]:loc[5]]
	if i := strings.Index(msg, " [recovered"); i >= 0 {
		msg = msg[:i]
	}
	var b strings.Builder
	b.WriteString(frameLines(firstFrame(e, out[loc[1]:])))
	fmt.Fprintf(&b, "    %s\n", c(red, out[loc[2]:loc[3]]+": "+msg))
	for _, m := range crashMeanings {
		if strings.Contains(msg, m.part) {
			b.WriteString(explain(m.text))
			break
		}
	}
	return out[:loc[0]], b.String(), true
}

func printedBefore(title, s string) string {
	s = strings.Trim(s, "\n")
	if strings.TrimSpace(s) == "" {
		return ""
	}
	lines := strings.Split(s, "\n")
	var b strings.Builder
	fmt.Fprintf(&b, "\n  %s\n", c(dim, title))
	for i, l := range lines {
		if i == maxPrinted {
			fmt.Fprintf(&b, "    %s\n", c(dim, fmt.Sprintf("... and %s", plural(len(lines)-i, "more line", "more lines"))))
			break
		}
		fmt.Fprintf(&b, "    %s\n", l)
	}
	return b.String()
}

// ---------- failing tests ----------

type testFailure struct {
	name string
	msgs []testMessage
	raw  []string // got:/want: blocks of examples
}

type testMessage struct{ where, text string }

var (
	failRE    = regexp.MustCompile(`^\s*--- FAIL: (\S+)`)
	passRE    = regexp.MustCompile(`^\s*--- (PASS|SKIP): |^=== |^(FAIL|PASS|ok|\?|exit status \d+)(\s|$)`)
	messageRE = regexp.MustCompile(`^\s+(\S+\.go:\d+): (.*)$`)
)

// parseTests reads the output of go test. stray holds the lines that are not
// from the testing package, usually the learner's own debug printing.
func parseTests(out string) (fails []testFailure, stray []string) {
	inMessage := false
	for l := range strings.Lines(out) {
		l = strings.TrimRight(l, "\r\n")
		if m := failRE.FindStringSubmatch(l); m != nil {
			fails = append(fails, testFailure{name: m[1]})
			inMessage = false
			continue
		}
		if passRE.MatchString(l) {
			inMessage = false
			continue
		}
		if len(fails) == 0 {
			stray = append(stray, l)
			continue
		}
		f := &fails[len(fails)-1]
		if m := messageRE.FindStringSubmatch(l); m != nil {
			inMessage = true
			f.msgs = append(f.msgs, testMessage{m[1], m[2]})
			continue
		}
		switch {
		case inMessage && strings.HasPrefix(l, "        "):
			f.msgs[len(f.msgs)-1].text += "\n" + l[8:]
		case strings.HasPrefix(f.name, "Example"):
			f.raw = append(f.raw, l)
		default:
			inMessage = false
			stray = append(stray, l)
		}
	}
	// A parent test fails only because its subtest did: drop the empty parent.
	fails = slices.DeleteFunc(fails, func(f testFailure) bool {
		return len(f.msgs) == 0 && len(f.raw) == 0 && slices.ContainsFunc(fails, func(o testFailure) bool {
			return strings.HasPrefix(o.name, f.name+"/")
		})
	})
	return fails, stray
}

// topLevel finds sep in s outside of quotes and brackets, or returns -1.
func topLevel(s, sep string) int {
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		if quote == 0 && depth == 0 && strings.HasPrefix(s[i:], sep) {
			return i
		}
		switch ch := s[i]; {
		case quote != 0:
			if ch == '\\' && quote == '"' {
				i++
			} else if ch == quote {
				quote = 0
			}
		case ch == '"' || ch == '`':
			quote = ch
		case strings.IndexByte("([{", ch) >= 0:
			depth++
		case strings.IndexByte(")]}", ch) >= 0:
			depth = max(0, depth-1)
		}
	}
	return -1
}

// gotWant splits the usual Go failure message, "F(x) = got, want y".
func gotWant(msg string) (what, got, want string, ok bool) {
	if strings.Contains(msg, ",\n") {
		msg = strings.Join(strings.Fields(msg), " ")
	}
	if strings.Contains(msg, "\n") {
		return "", "", "", false
	}
	for _, sep := range []string{", want ", "; want "} {
		i := topLevel(msg, sep)
		if i < 0 {
			continue
		}
		left, right := msg[:i], msg[i+len(sep):]
		if strings.HasPrefix(right, "it ") {
			return "", "", "", false
		}
		for _, s := range []string{": got ", " = ", ": "} {
			if j := topLevel(left, s); j >= 0 {
				return left[:j], left[j+len(s):], right, true
			}
		}
		if g, found := strings.CutPrefix(left, "got "); found {
			return "", g, right, true
		}
		return "", left, right, sep == ", want "
	}
	return "", "", "", false
}

func reportTests(e Exercise, out string) (title, report string) {
	raw := out
	var b strings.Builder
	title = "It compiles, but a test fails"

	rest, race := reportRace(e, out)
	if race != "" {
		title = "Data race: two goroutines use the same data at the same time"
		b.WriteString(race)
		out = rest
	}
	before, crash, crashed := reportCrash(e, out)
	fails, stray := parseTests(before)
	if crashed {
		title = "Your code crashed while a test was running"
		if strings.Contains(crash, "test timed out") {
			title = "A test never finished"
		}
		b.WriteString(crash)
		if n := len(fails); n > 0 && len(fails[n-1].msgs) == 0 {
			fmt.Fprintf(&b, "    %s\n", c(dim, "while running "+fails[n-1].name))
			fails = fails[:n-1]
		}
	} else if race == "" && len(fails) > 1 {
		title = fmt.Sprintf("It compiles, but %d tests fail", len(fails))
	}

	for _, f := range fails {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "  %s %s\n", c(red, "✗"), c(bold, f.name))
		shown := 0
		for i, m := range f.msgs {
			if strings.HasPrefix(m.where, "testing.go:") {
				continue // "race detected", already reported above
			}
			if shown == maxMessages {
				fmt.Fprintf(&b, "    %s\n", c(dim, fmt.Sprintf("... and %d more in this test", len(f.msgs)-i)))
				break
			}
			shown++
			b.WriteString(messageLines(m))
		}
		if shown == 0 && race != "" {
			fmt.Fprintf(&b, "    %s\n", c(dim, "fails because of the data race"))
		}
		if len(f.raw) > 0 {
			got, want, found := strings.Cut(strings.Join(f.raw, "\n"), "\nwant:\n")
			if g, ok := strings.CutPrefix(got, "got:\n"); found && ok {
				b.WriteString(reportOutput(want, g))
			} else {
				fmt.Fprintf(&b, "%s\n", indent(strings.Join(f.raw, "\n")))
			}
		}
	}
	if b.Len() == 0 {
		return "The tests did not pass", raw
	}
	b.WriteString(printedBefore("Your code also printed:", strings.Join(stray, "\n")))
	return title, b.String()
}

func messageLines(m testMessage) string {
	where := c(dim, "("+m.where+")")
	what, got, want, ok := gotWant(m.text)
	if !ok {
		return "    " + strings.ReplaceAll(m.text, "\n", "\n    ") + "  " + where + "\n"
	}
	if what == "" {
		what = "Result"
	}
	return fmt.Sprintf("    %s  %s\n      %s  %s\n      %s  %s\n", what, where,
		c(dim, "got "), c(red, got), c(dim, "want"), c(green, want))
}

// ---------- data races ----------

var accessRE = regexp.MustCompile(`(?mi)^(?:previous )?(?:atomic )?(read|write) at 0x.*$`)

// reportRace describes the first race and returns out without the race blocks.
func reportRace(e Exercise, out string) (rest, report string) {
	const bar = "==================\n"
	var b, keep strings.Builder
	races := 0
	for part := range strings.SplitSeq(out, bar) {
		if !strings.HasPrefix(part, "WARNING: DATA RACE") {
			keep.WriteString(part)
			continue
		}
		races++
		if races > 1 {
			continue
		}
		locs := accessRE.FindAllStringSubmatchIndex(part, 2)
		for i, loc := range locs {
			who := "One goroutine"
			if i == 1 {
				who = "Another goroutine"
			}
			verb := map[string]string{"read": "reads", "write": "writes"}[strings.ToLower(part[loc[2]:loc[3]])]
			end := len(part)
			if j := strings.Index(part[loc[1]:], "\n\n"); j >= 0 {
				end = loc[1] + j
			}
			fmt.Fprintf(&b, "  %s %s here:\n", who, verb)
			b.WriteString(frameLines(firstFrame(e, part[loc[1]:end])))
		}
		b.WriteString(explain("Without a lock, a channel or an atomic, updates get lost and values can be garbage."))
	}
	if races == 0 {
		return out, ""
	}
	if races > 1 {
		fmt.Fprintf(&b, "    %s\n", c(dim, fmt.Sprintf("(%d races were reported, this is the first)", races)))
	}
	return keep.String(), b.String()
}

// ---------- gofmt ----------

func reportGofmt(files, diff string) string {
	var b strings.Builder
	for f := range strings.Lines(files) {
		f = strings.TrimSpace(f)
		if rel, err := filepath.Rel(root, f); err == nil {
			f = rel
		}
		if f != "" {
			fmt.Fprintf(&b, "  %s\n", c(bold, f))
		}
	}
	b.WriteString(explain("The code is fine, only its layout is not. The gofmt tool can fix that for you."))
	b.WriteString("\n  " + c(dim, "What gofmt would change (red: yours, green: gofmt's):") + "\n")
	for l := range strings.Lines(diff) {
		l = strings.TrimRight(l, "\r\n")
		switch {
		case strings.HasPrefix(l, "diff "), strings.HasPrefix(l, "--- "), strings.HasPrefix(l, "+++ "), strings.HasPrefix(l, "@@"):
		case strings.HasPrefix(l, "-"):
			fmt.Fprintf(&b, "    %s\n", c(red, l))
		case strings.HasPrefix(l, "+"):
			fmt.Fprintf(&b, "    %s\n", c(green, l))
		}
	}
	return b.String()
}
