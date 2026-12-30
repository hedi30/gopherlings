// Command gopherlings is the exercise runner for the gopherlings course.
//
// Run it from anywhere inside the repository:
//
//	go run ./cmd/gopherlings          # watch mode: work through exercises in order
//	go run ./cmd/gopherlings list     # show progress
//	go run ./cmd/gopherlings hint     # hint for the current exercise
//	go run ./cmd/gopherlings help     # all commands
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const marker = "I AM NOT DONE"

// Exercise is one entry of the info/*.json files.
type Exercise struct {
	Name          string   `json:"name"`                     // directory name under exercises/ and solutions/
	Chapter       string   `json:"chapter"`                  // human readable chapter title
	Mode          string   `json:"mode"`                     // "run" (compare stdout) or "test" (go test)
	Output        string   `json:"output,omitempty"`         // run mode: expected stdout
	Hint          string   `json:"hint"`                     // shown on request
	Race          bool     `json:"race,omitempty"`           // test mode: use the race detector
	Gofmt         bool     `json:"gofmt,omitempty"`          // also require gofmt-clean files
	Stdin         string   `json:"stdin,omitempty"`          // run mode: data fed to stdin
	Args          []string `json:"args,omitempty"`           // run mode: program arguments
	EditableTests bool     `json:"editable_tests,omitempty"` // learner is expected to edit *_test.go
	PassAsIs      bool     `json:"pass_as_is,omitempty"`     // compiles fine as given; gated only by the marker
}

type Result struct {
	OK     bool
	Stage  string // which step failed: compile, vet, gofmt, run, output, test
	Title  string // the failure in one sentence
	Output string // what to show the learner
	Raw    string // the unprocessed tool output, if Output is a rewrite of it
}

var (
	root      string
	exercises []Exercise

	// installedRoot is the course directory, set by install.sh through
	// -ldflags so that the command works from any directory.
	installedRoot string
)

// ---------- terminal helpers ----------

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	dim    = "\033[2m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
)

func c(color, s string) string { return color + s + reset }

func clearScreen() { fmt.Print("\033[H\033[2J\033[3J") }

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, c(red, "error: ")+format+"\n", a...)
	os.Exit(1)
}

// ---------- loading ----------

func findRoot() string {
	if r := os.Getenv("GOPHERLINGS_ROOT"); r != "" {
		return r
	}
	dir, err := os.Getwd()
	if err != nil {
		die("%v", err)
	}
	for {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && bytes.HasPrefix(bytes.TrimSpace(mod), []byte("module gopherlings")) {
			if isDir(filepath.Join(dir, "info")) {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	if installedRoot == "" {
		die("run me from inside the gopherlings directory, or run ./install.sh there once to use me from anywhere")
	}
	if !isDir(filepath.Join(installedRoot, "info")) {
		die("the course is no longer in %s. Run ./install.sh in its new place", installedRoot)
	}
	return installedRoot
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// requireGo stops with a clear message when no usable Go is installed.
// Otherwise every exercise would seem to fail, whatever the learner does.
func requireGo() {
	if _, err := exec.LookPath("go"); err != nil {
		die("the go command was not found. Run ./install.sh in the gopherlings directory, or get Go from https://go.dev/dl/")
	}
	// With an older Go this downloads the version go.mod asks for.
	if out, err := run(context.Background(), "go", "version"); err != nil {
		die("this course needs a newer Go. Get it from https://go.dev/dl/\n\n%s", strings.TrimSpace(out))
	}
}

func loadExercises() []Exercise {
	files, err := filepath.Glob(filepath.Join(root, "info", "*.json"))
	if err != nil {
		die("%v", err)
	}
	slices.Sort(files)
	var all []Exercise
	seen := map[string]bool{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			die("%v", err)
		}
		var list []Exercise
		if err := json.Unmarshal(data, &list); err != nil {
			die("%s: %v", f, err)
		}
		for _, e := range list {
			if seen[e.Name] {
				die("%s: duplicate exercise %q", f, e.Name)
			}
			if e.Mode != "run" && e.Mode != "test" {
				die("%s: exercise %q has unknown mode %q", f, e.Name, e.Mode)
			}
			seen[e.Name] = true
			all = append(all, e)
		}
	}
	slices.SortStableFunc(all, func(a, b Exercise) int { return strings.Compare(a.Name, b.Name) })
	return all
}

// ---------- state ----------

type State struct {
	Done []string `json:"done"`
}

func statePath() string { return filepath.Join(root, ".gopherlings-state.json") }

func loadState() map[string]bool {
	done := map[string]bool{}
	data, err := os.ReadFile(statePath())
	if err != nil {
		return done
	}
	var s State
	if json.Unmarshal(data, &s) == nil {
		for _, n := range s.Done {
			done[n] = true
		}
	}
	return done
}

func saveState(done map[string]bool) {
	var s State
	for _, e := range exercises {
		if done[e.Name] {
			s.Done = append(s.Done, e.Name)
		}
	}
	data, _ := json.MarshalIndent(s, "", "  ")
	_ = os.WriteFile(statePath(), append(data, '\n'), 0o644)
}

func firstPending(done map[string]bool) int {
	for i, e := range exercises {
		if !done[e.Name] {
			return i
		}
	}
	return -1
}

// ---------- checking ----------

func goFiles(dir string) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			out = append(out, p)
		}
		return nil
	})
	return out
}

// findMarker returns the file and line of the "// I AM NOT DONE" line in dir.
func findMarker(dir string) (file string, line int, found bool) {
	for _, f := range goFiles(dir) {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		// Only a line that is exactly "// I AM NOT DONE" counts, so prose
		// that mentions the marker does not block progress.
		for i, l := range strings.Split(string(data), "\n") {
			if strings.TrimSpace(l) == "// "+marker {
				return f, i + 1, true
			}
		}
	}
	return "", 0, false
}

func hasMarker(dir string) bool {
	_, _, found := findMarker(dir)
	return found
}

// cappedBuffer keeps the first part of the output, so that a program that
// prints in an endless loop does not fill the memory.
type cappedBuffer struct{ buf bytes.Buffer }

func (b *cappedBuffer) Write(p []byte) (int, error) {
	const limit = 1 << 20
	if room := limit - b.buf.Len(); room > 0 {
		b.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// run runs a tool in the repository root and returns everything it printed.
// The output is never empty when err is not nil.
func run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = root
	var out cappedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	cmd.WaitDelay = 2 * time.Second
	err := cmd.Run()
	s := out.buf.String()
	if ctx.Err() == context.DeadlineExceeded {
		err = fmt.Errorf("%s took too long and was stopped", name)
		s += "\n" + err.Error()
	} else if err != nil && strings.TrimSpace(s) == "" {
		s = err.Error()
	}
	return s, err
}

// runTimeout is how long a run-mode program may take.
const runTimeout = 10 * time.Second

// runProgram builds a run-mode exercise and runs it. It does not use go run,
// because stopping go run would leave an endless program running.
func runProgram(ctx context.Context, e Exercise, pkg string) Result {
	tmp, err := os.MkdirTemp("", "gopherlings-")
	if err != nil {
		return Result{Stage: "run", Title: "Could not create a temporary directory", Output: err.Error()}
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "program")
	if out, err := run(ctx, "go", "build", "-o", bin, pkg); err != nil {
		return Result{Stage: "compile", Title: "Go can't compile this yet", Output: reportProblems(e, out, true), Raw: out}
	}

	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, e.Args...)
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(e.Stdin)
	var o, eb cappedBuffer
	cmd.Stdout = &o
	cmd.Stderr = &eb
	cmd.WaitDelay = 2 * time.Second
	err = cmd.Run()
	stdout, stderr := o.buf.String(), eb.buf.String()

	switch {
	case ctx.Err() == context.DeadlineExceeded:
		return Result{
			Stage: "run",
			Title: fmt.Sprintf("Your program never finished (stopped after %v)", runTimeout),
			Output: explain("Look for a loop that never ends, or something that waits forever.") +
				printedBefore("It printed:", stdout+stderr),
			Raw: stdout + stderr,
		}
	case err != nil:
		res := Result{Stage: "run", Raw: stdout + stderr + "\n" + err.Error()}
		if before, crash, ok := reportCrash(e, stderr); ok {
			res.Title = "Your program crashed"
			res.Output = crash + printedBefore("Before the crash it printed:", stdout+before)
		} else {
			res.Title = "Your program stopped with an error (" + err.Error() + ")"
			res.Output = printedBefore("It printed:", stdout+stderr)
		}
		return res
	case normalize(stdout) != normalize(e.Output):
		return Result{
			Stage:  "output",
			Title:  "It runs, but prints the wrong thing",
			Output: reportOutput(e.Output, stdout) + printedBefore("It also printed to stderr:", stderr),
			Raw:    stdout + stderr,
		}
	}
	return Result{OK: true, Output: stdout + stderr}
}

func normalize(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// check verifies one exercise living in base ("exercises" or "solutions").
func check(e Exercise, base string) Result {
	dir := filepath.Join(root, base, e.Name)
	if _, err := os.Stat(dir); err != nil {
		return Result{Stage: "missing", Output: fmt.Sprintf("%s does not exist", dir)}
	}
	pkg := "./" + base + "/" + e.Name
	// Generous, because the first build on a new machine also compiles the
	// standard library. The programs and tests have their own shorter limits.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if out, err := run(ctx, "go", "vet", pkg+"/..."); err != nil {
		return vetResult(ctx, e, pkg, out)
	}
	if e.Gofmt {
		files, err := run(ctx, "gofmt", "-l", dir)
		if err != nil {
			return Result{Stage: "gofmt", Title: "Could not run gofmt", Output: files}
		}
		if strings.TrimSpace(files) != "" {
			diff, _ := run(ctx, "gofmt", "-d", dir)
			return Result{Stage: "gofmt", Title: "It works, but it is not formatted", Output: reportGofmt(files, diff), Raw: diff}
		}
	}
	switch e.Mode {
	case "run":
		return runProgram(ctx, e, pkg)
	case "test":
		args := []string{"test", "-count=1", "-timeout=45s"}
		if e.Race {
			args = append(args, "-race")
		}
		out, err := run(ctx, "go", append(args, pkg+"/...")...)
		if err != nil {
			title, report := reportTests(e, out)
			return Result{Stage: "test", Title: title, Output: report, Raw: out}
		}
		return Result{OK: true, Output: out}
	}
	return Result{Stage: "config", Title: "This exercise is misconfigured", Output: "unknown mode " + e.Mode}
}

// vetResult explains a failed go vet, which is either a compile error or a
// likely bug in code that does compile.
func vetResult(ctx context.Context, e Exercise, pkg, vet string) Result {
	// vet stops at the first compile error, go build lists them all.
	if out, err := run(ctx, "go", "build", "-o", os.DevNull, pkg+"/..."); err != nil && len(parseProblems(out)) > 0 {
		return Result{Stage: "compile", Title: "Go can't compile this yet", Output: reportProblems(e, out, true), Raw: out}
	}
	if len(parseProblems(vet)) > 0 && !strings.Contains(vet, "vet: ") {
		return Result{Stage: "vet", Title: "It compiles, but go vet found a mistake", Output: reportProblems(e, vet, false), Raw: vet}
	}
	return Result{Stage: "compile", Title: "Go can't compile this yet", Output: reportProblems(e, vet, true), Raw: vet}
}

// tamperWarning reports test files that differ from the pristine ones in solutions/.
func tamperWarning(e Exercise) string {
	if e.EditableTests {
		return ""
	}
	var changed []string
	exDir := filepath.Join(root, "exercises", e.Name)
	for _, f := range goFiles(exDir) {
		if !strings.HasSuffix(f, "_test.go") {
			continue
		}
		rel, _ := filepath.Rel(exDir, f)
		a, _ := os.ReadFile(f)
		b, err := os.ReadFile(filepath.Join(root, "solutions", e.Name, rel))
		if err == nil && !bytes.Equal(a, b) {
			changed = append(changed, rel)
		}
	}
	if len(changed) == 0 {
		return ""
	}
	return c(yellow, "warning: you edited "+strings.Join(changed, ", ")+
		" - the tests are the spec, fix the code instead. `gopherlings reset "+e.Name+"` restores the exercise.")
}

// ---------- display ----------

func progressBar(done, total int) string {
	const width = 40
	filled := 0
	if total > 0 {
		filled = done * width / total
	}
	return fmt.Sprintf("[%s%s] %d/%d (%.0f%%)", c(green, strings.Repeat("#", filled)),
		c(dim, strings.Repeat("-", width-filled)), done, total, 100*float64(done)/float64(max(total, 1)))
}

func countDone(done map[string]bool) int {
	n := 0
	for _, e := range exercises {
		if done[e.Name] {
			n++
		}
	}
	return n
}

func mainFile(e Exercise) string {
	dir := filepath.Join("exercises", e.Name)
	files := goFiles(filepath.Join(root, dir))
	var nonTest []string
	for _, f := range files {
		if e.EditableTests || !strings.HasSuffix(f, "_test.go") {
			rel, _ := filepath.Rel(root, f)
			nonTest = append(nonTest, rel)
		}
	}
	if len(nonTest) == 0 {
		return dir
	}
	return strings.Join(nonTest, ", ")
}

func render(e Exercise, idx int, res Result, done map[string]bool, showHint, showRaw bool) {
	clearScreen()
	fmt.Printf("%s  %s\n\n", c(bold+cyan, "gopherlings"), progressBar(countDone(done), len(exercises)))
	fmt.Printf("%s %s  %s\n", c(bold, fmt.Sprintf("Exercise %d/%d:", idx+1, len(exercises))), c(bold, e.Name), c(dim, "("+e.Chapter+")"))
	fmt.Printf("Edit: %s\n\n", c(cyan, mainFile(e)))

	if res.OK {
		if strings.TrimSpace(res.Output) != "" {
			fmt.Println(strings.TrimRight(res.Output, "\n"))
			fmt.Println()
		}
		fmt.Println(c(green+bold, "✓ It works!"))
		fmt.Println(markerNote(e))
	} else {
		printFailure(res, showRaw)
	}
	if w := tamperWarning(e); w != "" {
		fmt.Println("\n" + w)
	}
	if showHint {
		fmt.Printf("\n%s\n%s\n", c(yellow+bold, "Hint:"), e.Hint)
	}
	fmt.Printf("\n%s\n", c(dim, "Save the file to re-check.  Type a letter, then Enter: h hint · v Go's own output · l list · r rerun · q quit"))
}

func printFailure(res Result, showRaw bool) {
	fmt.Printf("%s\n\n", c(red+bold, "✗ "+res.Title))
	fmt.Println(strings.TrimRight(res.Output, "\n"))
	if showRaw && res.Raw != "" {
		fmt.Printf("\n%s\n%s\n", c(bold, "Go's own output:"), strings.TrimRight(res.Raw, "\n"))
	}
}

// markerNote says which line to delete to finish an exercise that passes.
func markerNote(e Exercise) string {
	f, line, found := findMarker(filepath.Join(root, "exercises", e.Name))
	if !found {
		return ""
	}
	if rel, err := filepath.Rel(root, f); err == nil {
		f = rel
	}
	return fmt.Sprintf("To move on, delete line %d of %s and save:\n\n    %s", line, f, c(yellow, "// "+marker))
}

// ---------- watch mode ----------

// snapshot fingerprints every file in dir (templates and testdata count too).
func snapshot(dir string) string {
	var b strings.Builder
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if st, err := d.Info(); err == nil {
			fmt.Fprintf(&b, "%s:%d:%d;", p, st.ModTime().UnixNano(), st.Size())
		}
		return nil
	})
	return b.String()
}

func watch() {
	done := loadState()
	lines := make(chan string)
	go func() {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			lines <- strings.TrimSpace(sc.Text())
		}
		close(lines)
	}()

	for {
		idx := firstPending(done)
		if idx < 0 {
			finale()
			return
		}
		e := exercises[idx]
		dir := filepath.Join(root, "exercises", e.Name)
		showHint, showRaw := false, false

		for {
			fmt.Printf("\r%s", c(dim, "checking "+e.Name+"..."))
			// Taken before the check, so a save during a slow check counts.
			snap := snapshot(dir)
			res := check(e, "exercises")
			if res.OK && !hasMarker(dir) {
				done[e.Name] = true
				saveState(done)
				clearScreen()
				if strings.TrimSpace(res.Output) != "" {
					fmt.Println(strings.TrimRight(res.Output, "\n") + "\n")
				}
				fmt.Println(c(green+bold, "✓ "+e.Name+" done!"))
				time.Sleep(1200 * time.Millisecond)
				break
			}
			render(e, idx, res, done, showHint, showRaw)

			tick := time.NewTicker(300 * time.Millisecond)
		wait:
			for {
				select {
				case <-tick.C:
					if s := snapshot(dir); s != snap {
						time.Sleep(100 * time.Millisecond) // let editors finish writing
						break wait
					}
				case l, ok := <-lines:
					if !ok {
						lines = nil
						continue
					}
					switch l {
					case "h", "hint":
						showHint = !showHint
						render(e, idx, res, done, showHint, showRaw)
					case "v", "verbose":
						showRaw = !showRaw
						render(e, idx, res, done, showHint, showRaw)
					case "l", "list":
						clearScreen()
						list(done, idx)
						fmt.Println(c(dim, "\npress Enter to go back"))
					case "r", "rerun", "":
						break wait
					case "q", "quit", "exit":
						tick.Stop()
						fmt.Println("bye! run gopherlings again to pick up where you left off.")
						return
					default:
						fmt.Println(c(dim, "unknown command; h hint · v Go's own output · l list · r rerun · q quit"))
					}
				}
			}
			tick.Stop()
		}
	}
}

func finale() {
	clearScreen()
	fmt.Println(c(green+bold, `
   ʕ◔ϖ◔ʔ  You finished every gopherlings exercise!
`))
	fmt.Println(`You can now read, write, test and debug real Go code.
Next: read CONTRIBUTING-TO-GO.md in this repository - it walks you through
picking a real project, finding a good first issue and sending your first patch.`)
}

// ---------- other commands ----------

func list(done map[string]bool, current int) {
	chapter := ""
	for i, e := range exercises {
		if e.Chapter != chapter {
			chapter = e.Chapter
			fmt.Printf("\n%s\n", c(bold, chapter))
		}
		mark := c(dim, "·")
		switch {
		case done[e.Name]:
			mark = c(green, "✓")
		case i == current:
			mark = c(yellow, "▶")
		}
		fmt.Printf("  %s %s\n", mark, e.Name)
	}
	fmt.Printf("\n%s\n", progressBar(countDone(done), len(exercises)))
}

func lookup(arg string, done map[string]bool) (int, Exercise) {
	if arg == "" {
		i := firstPending(done)
		if i < 0 {
			die("all exercises are done")
		}
		return i, exercises[i]
	}
	if n, err := strconv.Atoi(arg); err == nil {
		for i, e := range exercises {
			if p, _, _ := strings.Cut(e.Name, "_"); p == fmt.Sprintf("%03d", n) {
				return i, e
			}
		}
	}
	for i, e := range exercises {
		if e.Name == arg || strings.HasPrefix(e.Name, arg) {
			return i, e
		}
	}
	die("no exercise matches %q", arg)
	return 0, Exercise{}
}

func cmdRun(arg string) {
	done := loadState()
	_, e := lookup(arg, done)
	res := check(e, "exercises")
	if !res.OK {
		fmt.Println(c(bold, e.Name))
		printFailure(res, false)
		os.Exit(1)
	}
	fmt.Println(strings.TrimRight(res.Output, "\n"))
	if note := markerNote(e); note != "" {
		fmt.Printf("%s\n%s\n", c(green+bold, "✓ "+e.Name+" works!"), note)
		return
	}
	done[e.Name] = true
	saveState(done)
	fmt.Println(c(green+bold, "✓ "+e.Name))
}

func cmdVerify() {
	done := map[string]bool{}
	results := checkAll("exercises", exercises)
	failed := 0
	for i, e := range exercises {
		r := results[i]
		marked := hasMarker(filepath.Join(root, "exercises", e.Name))
		switch {
		case r.OK && !marked:
			done[e.Name] = true
			fmt.Printf("%s %s\n", c(green, "✓"), e.Name)
		case r.OK:
			failed++
			fmt.Printf("%s %s %s\n", c(yellow, "•"), e.Name, c(dim, "(marker still present)"))
		default:
			failed++
			fmt.Printf("%s %s %s\n", c(red, "✗"), e.Name, c(dim, "("+r.Stage+")"))
		}
	}
	saveState(done)
	fmt.Printf("\n%s\n", progressBar(countDone(done), len(exercises)))
	if failed > 0 {
		os.Exit(1)
	}
}

func checkAll(base string, list []Exercise) []Result {
	results := make([]Result, len(list))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, e := range list {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = check(e, base)
		})
	}
	wg.Wait()
	return results
}

func cmdReset(arg string) {
	if arg == "" {
		die("usage: gopherlings reset <exercise>")
	}
	done := loadState()
	_, e := lookup(arg, done)
	path := filepath.Join("exercises", e.Name)
	out, err := run(context.Background(), "git", "checkout", "pristine", "--", path)
	if err != nil {
		die("could not restore %s from the `pristine` git tag. Run `git fetch --tags` and try again.\n\n%s", path, out)
	}
	delete(done, e.Name)
	saveState(done)
	fmt.Println(c(green, "restored "+path))
}

func cmdSolution(arg string) {
	done := loadState()
	_, e := lookup(arg, done)
	if !done[e.Name] {
		fmt.Println(c(yellow, "You have not finished "+e.Name+" yet. Try `gopherlings hint` first - struggling is where the learning happens."))
		fmt.Print("Show the solution anyway? [y/N] ")
		var ans string
		fmt.Scanln(&ans)
		if !strings.EqualFold(strings.TrimSpace(ans), "y") {
			return
		}
	}
	for _, f := range goFiles(filepath.Join(root, "solutions", e.Name)) {
		if strings.HasSuffix(f, "_test.go") && !e.EditableTests {
			continue
		}
		rel, _ := filepath.Rel(root, f)
		data, _ := os.ReadFile(f)
		fmt.Printf("%s\n%s\n", c(cyan+bold, "==> "+rel), data)
	}
}

// cmdDev is for course authors: every exercise must start broken, every solution must pass.
func cmdDev(args []string) {
	if len(args) == 0 || args[0] != "check" {
		die("usage: gopherlings dev check [from-to]   e.g. dev check 031-058")
	}
	list := exercises
	if len(args) > 1 {
		lo, hi, _ := strings.Cut(args[1], "-")
		if hi == "" {
			hi = lo
		}
		list = nil
		for _, e := range exercises {
			p, _, _ := strings.Cut(e.Name, "_")
			if p >= pad(lo) && p <= pad(hi) {
				list = append(list, e)
			}
		}
	}
	// Directories without an info entry are a mistake too.
	known := map[string]bool{}
	for _, e := range exercises {
		known[e.Name] = true
	}
	problems := 0
	for _, base := range []string{"exercises", "solutions"} {
		ents, _ := os.ReadDir(filepath.Join(root, base))
		for _, d := range ents {
			if d.IsDir() && !known[d.Name()] {
				problems++
				fmt.Printf("%s %s/%s has no entry in info/*.json\n", c(red, "✗"), base, d.Name())
			}
		}
	}

	exRes := checkAll("exercises", list)
	solRes := checkAll("solutions", list)
	for i, e := range list {
		var issues []string
		exDir := filepath.Join(root, "exercises", e.Name)
		solDir := filepath.Join(root, "solutions", e.Name)
		if !solRes[i].OK {
			issues = append(issues, "solution fails ("+solRes[i].Stage+"):\n"+indent(solRes[i].Output))
		}
		if hasMarker(solDir) {
			issues = append(issues, "solution contains the marker")
		}
		if e.PassAsIs {
			if !hasMarker(exDir) {
				issues = append(issues, "pass_as_is exercise needs the marker")
			}
		} else if exRes[i].OK {
			issues = append(issues, "exercise already passes as given (learner has nothing to do)")
		}
		if exRes[i].Stage == "missing" {
			issues = append(issues, "exercise directory missing")
		}
		if w := tamperWarning(e); w != "" {
			issues = append(issues, "test files differ between exercise and solution")
		}
		if strings.TrimSpace(e.Hint) == "" {
			issues = append(issues, "no hint")
		}
		if len(issues) == 0 {
			fmt.Printf("%s %s %s\n", c(green, "✓"), e.Name, c(dim, "(exercise fails at: "+exRes[i].Stage+")"))
			continue
		}
		problems++
		fmt.Printf("%s %s\n", c(red, "✗"), e.Name)
		for _, is := range issues {
			fmt.Println("    " + is)
		}
	}
	fmt.Printf("\n%d checked, %d problems\n", len(list), problems)
	if problems > 0 {
		os.Exit(1)
	}
}

func pad(s string) string {
	n, err := strconv.Atoi(s)
	if err != nil {
		die("bad range %q", s)
	}
	return fmt.Sprintf("%03d", n)
}

func indent(s string) string {
	s = strings.TrimRight(s, "\n")
	return "      " + strings.ReplaceAll(s, "\n", "\n      ")
}

func usage() {
	fmt.Print(`gopherlings - learn Go by fixing small programs

usage:
  gopherlings                 watch mode: check the current exercise every time you save
  gopherlings list            show all exercises and your progress
  gopherlings hint [ex]       show the hint for the current (or given) exercise
  gopherlings run [ex]        check one exercise once
  gopherlings verify          re-check every exercise and rebuild your progress
  gopherlings reset <ex>      restore an exercise to its original state
  gopherlings solution [ex]   show the reference solution
  gopherlings dev check [a-b] (authors) check exercises fail and solutions pass

<ex> can be a number (7), a prefix (007) or a full name (007_for_loops).
`)
}

func main() {
	root = findRoot()
	exercises = loadExercises()
	if len(exercises) == 0 {
		die("no exercises found in info/*.json")
	}
	args := os.Args[1:]
	arg := func(i int) string {
		if len(args) > i {
			return args[i]
		}
		return ""
	}
	switch arg(0) {
	case "", "watch", "run", "verify", "dev":
		requireGo()
	}
	switch arg(0) {
	case "", "watch":
		watch()
	case "list", "ls":
		done := loadState()
		list(done, firstPending(done))
	case "hint":
		_, e := lookup(arg(1), loadState())
		fmt.Printf("%s\n%s\n", c(yellow+bold, "Hint for "+e.Name+":"), e.Hint)
	case "run":
		cmdRun(arg(1))
	case "verify":
		cmdVerify()
	case "reset":
		cmdReset(arg(1))
	case "solution", "solutions":
		cmdSolution(arg(1))
	case "dev":
		cmdDev(args[1:])
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
}
