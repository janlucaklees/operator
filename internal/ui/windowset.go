package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/creack/pty"
)

var (
	pendingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	runningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	doneStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	failedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	headerStyle  = lipgloss.NewStyle().Bold(true)
)

const (
	winPending = iota
	winRunning
	winDone
	winFailed
)

// Handle is an opaque reference to a registered window, used to declare execution dependencies.
type Handle struct{ w *window }

// WaitFor declares that this window must not start until all dep windows have finished.
// If any dep fails, this window is marked failed without running its command.
func (h Handle) WaitFor(deps ...Handle) {
	for _, d := range deps {
		h.w.waitFor = append(h.w.waitFor, d.w)
	}
}

// window holds one command's captured output and display state. Incoming PTY
// output is interpreted as a minimal line-oriented terminal, so lines hold
// what a terminal would show, with SGR color sequences preserved.
type window struct {
	label    string
	prefix   string
	cmd      *exec.Cmd
	lines    []string // completed lines
	partial  string   // current line being written
	pending  bool     // cursor was reset to line start; next write replaces partial
	carry    []byte   // incomplete trailing escape sequence, waiting for more data
	raw      bytes.Buffer
	status   int
	exitCode int
	done     chan struct{} // closed when this window finishes (success or failure)
	waitFor  []*window    // windows that must finish before this one starts
}

// OutputFormat selects how WindowSet reports results after all commands finish.
type OutputFormat int

const (
	FormatNormal OutputFormat = iota // animated TUI / non-TTY passthrough (default)
	FormatJSON
	FormatXML
)

// outputStrategy is the private interface for structured output modes.
// A nil strategy means FormatNormal.
type outputStrategy interface {
	write(out io.Writer, windows []*window)
}

// --- JSON strategy ---

type jsonStrategy struct{}

func (jsonStrategy) write(out io.Writer, windows []*window) {
	type jsonCommand struct {
		Command  []string `json:"command"`
		ExitCode int      `json:"exit_code"`
		Output   string   `json:"output"`
	}
	type jsonOutput struct {
		Commands []jsonCommand `json:"commands"`
	}
	result := jsonOutput{Commands: make([]jsonCommand, 0, len(windows))}
	for _, w := range windows {
		result.Commands = append(result.Commands, jsonCommand{
			Command:  w.cmd.Args,
			ExitCode: w.exitCode,
			Output:   StripANSI(strings.Join(w.lines, "\n")),
		})
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	enc.Encode(result) //nolint:errcheck
}

// --- XML strategy ---

type xmlStrategy struct{}

func (xmlStrategy) write(out io.Writer, windows []*window) {
	for _, w := range windows {
		lines := make([]string, len(w.lines))
		for i, l := range w.lines {
			lines[i] = StripANSI(l)
		}
		cmd := strings.Join(w.cmd.Args, " ")
		cmd = strings.ReplaceAll(cmd, "&", "&amp;")
		cmd = strings.ReplaceAll(cmd, "\"", "&quot;")
		fmt.Fprintf(out, "<command cmd=\"%s\" exit_code=\"%d\">\n<stdout>\n%s\n</stdout>\n</command>\n", //nolint:errcheck
			cmd, w.exitCode, strings.Join(lines, "\n"))
	}
}

// feed advances the terminal interpretation with the next chunk of PTY output.
// Escape sequences split across chunks are carried over to the next call.
func (w *window) feed(p []byte) {
	w.raw.Write(p)

	data := p
	if len(w.carry) > 0 {
		data = append(w.carry, p...)
		w.carry = nil
	}

	parser := ansi.GetParser()
	defer ansi.PutParser(parser)

	var state byte
	for len(data) > 0 {
		seq, _, n, newState := ansi.DecodeSequence(data, state, parser)
		if n == 0 {
			break
		}
		if n == len(data) && newState != byte(ansi.NormalState) {
			// Incomplete sequence at the end of the chunk; reparse it once
			// the rest arrives.
			w.carry = append(w.carry, data...)
			return
		}
		w.interpret(seq, parser)
		data = data[n:]
		state = newState
	}
}

func (w *window) interpret(seq []byte, parser *ansi.Parser) {
	switch {
	case ansi.HasCsiPrefix(seq):
		w.csi(seq, parser)
	case ansi.HasEscPrefix(seq):
		// Non-CSI escape sequences (OSC titles etc.) carry no line content.
	case len(seq) == 1 && (seq[0] < 0x20 || seq[0] == 0x7f):
		w.control(seq[0])
	default:
		w.write(string(seq))
	}
}

func (w *window) control(c byte) {
	switch c {
	case '\n':
		w.lines = append(w.lines, w.partial)
		w.partial = ""
		w.pending = false
	case '\r':
		w.pending = true
	case '\t':
		w.write("\t")
	}
}

func (w *window) csi(seq []byte, parser *ansi.Parser) {
	switch ansi.Cmd(parser.Command()).Final() {
	case 'A': // cursor up: the app is about to redraw the lines above
		n, _ := parser.Param(0, 1)
		if n < 1 {
			n = 1
		}
		if n > len(w.lines) {
			n = len(w.lines)
		}
		w.lines = w.lines[:len(w.lines)-n]
	case 'G': // cursor to column: next write restarts the line
		w.pending = true
	case 'K': // erase in line
		if n, _ := parser.Param(0, 0); n == 2 || w.pending {
			w.partial = ""
		}
	case 'm': // SGR color/style: keep for the failed display
		w.write(string(seq))
	}
}

// write appends to the current line, honouring a pending line restart.
func (w *window) write(s string) {
	if w.pending {
		w.partial = ""
		w.pending = false
	}
	w.partial += s
}

// flush commits an unterminated final line once the command has exited.
func (w *window) flush() {
	if w.partial != "" {
		w.lines = append(w.lines, w.partial)
		w.partial = ""
	}
}

// tail returns the last n display lines, including the in-progress one.
func (w *window) tail(n int) []string {
	all := w.lines
	if w.partial != "" {
		all = append(append([]string{}, all...), w.partial)
	}
	if len(all) > n {
		all = all[len(all)-n:]
	}
	return all
}

func (w *window) verb() string {
	switch w.status {
	case winDone:
		return "Done"
	case winFailed:
		return "Failed"
	default:
		return "Running"
	}
}

func (w *window) dot(frame int) string {
	const circle = "⬤"
	switch w.status {
	case winPending:
		return pendingStyle.Render(circle)
	case winRunning:
		if frame%2 == 0 {
			return runningStyle.Render(circle)
		}
		return runningStyle.Faint(true).Render(circle)
	case winDone:
		return doneStyle.Render(circle)
	default: // winFailed
		return failedStyle.Render(circle)
	}
}

// render prints the window and returns the number of terminal rows written,
// accounting for lines that wrap at the given terminal width.
func (w *window) render(out io.Writer, width, frame int) int {
	rows := 0
	if w.label != "" {
		rows += printRow(out, headerText(w.prefix, w.dot(frame), w.verb(), w.label), width)
	}
	switch w.status {
	case winRunning:
		for _, line := range w.tail(windowLines) {
			line = ansi.Truncate(StripANSI(line), max(width-3, 1), "…")
			rows += printRow(out, streamStyle.Render(line), width)
		}
	case winFailed:
		for _, line := range w.lines {
			rows += printRow(out, "  "+line, width)
		}
	}
	return rows
}

// printRow writes one line and returns how many terminal rows it occupies.
func printRow(out io.Writer, s string, width int) int {
	fmt.Fprintln(out, s)
	sw := ansi.StringWidth(s)
	if width <= 0 || sw <= width {
		return 1
	}
	return (sw + width - 1) / width
}

func headerText(prefix, dot, verb, label string) string {
	return headerStyle.Render(prefix) + dot + " " + headerStyle.Render(verb+" "+label)
}

// StripANSI removes all ANSI escape sequences.
func StripANSI(s string) string {
	return ansi.Strip(s)
}

// WindowSet runs multiple commands in parallel, each displayed in its own
// rolling window of the last few output lines. Successful commands collapse
// to a dot-marked header; failed commands re-print their full output.
type WindowSet struct {
	mu        sync.Mutex
	out       io.Writer
	width     func() int
	windows   []*window
	rendered  int
	animFrame int
	strategy  outputStrategy
}

// SetFormat switches the WindowSet to the given output format. FormatNormal
// (the default) uses the animated TUI on TTY and raw passthrough otherwise.
// FormatJSON and FormatXML suppress live output and write structured results
// to ws.out after all commands finish.
func (ws *WindowSet) SetFormat(f OutputFormat) {
	switch f {
	case FormatJSON:
		ws.strategy = jsonStrategy{}
	case FormatXML:
		ws.strategy = xmlStrategy{}
	default:
		ws.strategy = nil
	}
}

func (ws *WindowSet) suppressLiveOutput() bool {
	return ws.strategy != nil
}

func NewWindowSet() *WindowSet {
	return &WindowSet{out: os.Stdout, width: terminalWidth}
}

// startAnimTicker drives the running-dot pulse on TTY by incrementing animFrame
// at a fixed interval. Returns a stop function that must be called when done.
func (ws *WindowSet) startAnimTicker() func() {
	if !isTTY {
		return func() {}
	}
	stop := make(chan struct{})
	ticker := time.NewTicker(500 * time.Millisecond)
	go func() {
		for {
			select {
			case <-ticker.C:
				ws.update(func() { ws.animFrame++ })
			case <-stop:
				ticker.Stop()
				return
			}
		}
	}()
	return func() { close(stop) }
}

func terminalWidth() int {
	if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
		return w
	}
	return 80
}

// Add registers a command with a display prefix and label. Must be called before Run.
// Returns a Handle that can be passed to Handle.WaitFor to declare execution dependencies.
func (ws *WindowSet) Add(prefix, label string, cmd *exec.Cmd) Handle {
	w := &window{
		prefix: prefix,
		label:  label,
		cmd:    cmd,
		done:   make(chan struct{}),
	}
	ws.windows = append(ws.windows, w)
	return Handle{w: w}
}

func failedWindows(windows []*window) []*window {
	var out []*window
	for _, w := range windows {
		if w.exitCode != 0 {
			out = append(out, w)
		}
	}
	return out
}

// RunSequential starts all registered commands one at a time, in registration
// order, blocking until each finishes before starting the next. All windows
// are shown upfront so the user can see upcoming steps. Returns an error if
// any command exits with a non-zero status.
func (ws *WindowSet) RunSequential() error {
	stopAnim := ws.startAnimTicker()
	defer stopAnim()

	if !ws.suppressLiveOutput() {
		if isTTY {
			ws.mu.Lock()
			ws.redraw()
			ws.mu.Unlock()
		} else {
			for _, w := range ws.windows {
				fmt.Fprintln(ws.out, headerText(w.prefix, w.dot(0), w.verb(), w.label))
			}
		}
	}

	var failedAt int = -1
	for i, w := range ws.windows {
		ws.runOne(w) //nolint:errcheck
		if w.status == winFailed {
			failedAt = i
			break
		}
	}
	// Close done channels for any windows that were skipped due to early exit,
	// so callers waiting on them don't deadlock.
	if failedAt >= 0 {
		for _, w := range ws.windows[failedAt+1:] {
			ws.update(func() {
				w.status = winFailed
				w.exitCode = -1
			})
			close(w.done)
		}
	}

	if ws.strategy != nil {
		ws.strategy.write(ws.out, failedWindows(ws.windows))
	}
	if failedAt >= 0 {
		return fmt.Errorf("one or more commands failed")
	}
	return nil
}

// Run starts all registered commands, respecting any WaitFor dependencies, and blocks
// until all finish. Commands with no unsatisfied deps start immediately in parallel;
// others start as soon as their deps complete. Returns an error if any command fails.
func (ws *WindowSet) Run() error {
	stopAnim := ws.startAnimTicker()
	defer stopAnim()

	if !ws.suppressLiveOutput() {
		if isTTY {
			ws.mu.Lock()
			ws.redraw()
			ws.mu.Unlock()
		} else {
			for _, w := range ws.windows {
				fmt.Fprintln(ws.out, headerText(w.prefix, w.dot(0), w.verb(), w.label))
			}
		}
	}

	var wg sync.WaitGroup
	for _, w := range ws.windows {
		wg.Add(1)
		go func(w *window) {
			defer wg.Done()
			ws.runOne(w) //nolint:errcheck — failure is reflected in w.status
		}(w)
	}
	wg.Wait()

	if ws.strategy != nil {
		ws.strategy.write(ws.out, failedWindows(ws.windows))
	}

	for _, w := range ws.windows {
		if w.status == winFailed {
			return fmt.Errorf("one or more commands failed")
		}
	}
	return nil
}

// runOne executes one window's command in a PTY, feeding its output into the
// window and redrawing on every chunk. On a non-TTY stdout the output is
// streamed through instead. It waits for any declared WaitFor dependencies
// before starting, and closes w.done when it finishes (success or failure).
func (ws *WindowSet) runOne(w *window) error {
	// Wait for dependencies; propagate failure if any dep failed.
	for _, dep := range w.waitFor {
		<-dep.done
		if dep.status == winFailed {
			ws.update(func() {
				w.status = winFailed
				w.exitCode = -1
			})
			close(w.done)
			return fmt.Errorf("dependency failed")
		}
	}

	ws.update(func() { w.status = winRunning })

	// Size the PTY to fit inside the window's indentation, so the child
	// formats its output for the space it will actually be displayed in.
	ptmx, err := pty.StartWithSize(w.cmd, &pty.Winsize{
		Rows: 50,
		Cols: uint16(max(ws.width()-2, 20)),
	})
	if err != nil {
		ws.update(func() {
			w.status = winFailed
			w.exitCode = -1
		})
		close(w.done)
		return err
	}
	defer ptmx.Close()

	buf := make([]byte, 4096)
	for {
		n, readErr := ptmx.Read(buf)
		if n > 0 {
			ws.update(func() {
				w.feed(buf[:n])
				if !isTTY && !ws.suppressLiveOutput() {
					os.Stdout.Write(buf[:n]) //nolint:errcheck
				}
			})
		}
		if readErr != nil {
			break // EIO on child exit is expected on Linux
		}
	}

	err = w.cmd.Wait()
	ws.update(func() {
		w.flush()
		w.exitCode = w.cmd.ProcessState.ExitCode()
		if err != nil {
			w.status = winFailed
		} else {
			w.status = winDone
		}
	})
	close(w.done)
	return err
}

// update applies fn under the lock and redraws the whole set.
func (ws *WindowSet) update(fn func()) {
	ws.mu.Lock()
	fn()
	if isTTY && !ws.suppressLiveOutput() {
		ws.redraw()
	}
	ws.mu.Unlock()
}

// redraw clears the previously rendered output and reprints all windows.
// Caller must hold ws.mu.
func (ws *WindowSet) redraw() {
	if ws.rendered > 0 {
		fmt.Fprintf(ws.out, "\033[%dA", ws.rendered)
	}
	fmt.Fprint(ws.out, "\033[J")

	width := ws.width()
	rows := 0
	for i, w := range ws.windows {
		rows += w.render(ws.out, width, ws.animFrame)
		if i < len(ws.windows)-1 {
			fmt.Fprintln(ws.out)
			rows++
		}
	}
	ws.rendered = rows
}

// Run executes cmd in a PTY, showing a live window of its last few output
// lines. The window collapses on success; on failure the command's full
// output is printed instead. Returns the complete raw output.
func Run(cmd *exec.Cmd) ([]byte, error) {
	ws := NewWindowSet()
	w := &window{cmd: cmd}
	ws.windows = []*window{w}
	err := ws.runOne(w)
	return w.raw.Bytes(), err
}

// RunSilent executes cmd in a PTY without any display and returns its output.
func RunSilent(cmd *exec.Cmd) ([]byte, error) {
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("pty start: %w", err)
	}
	defer ptmx.Close()

	var buf bytes.Buffer
	io.Copy(&buf, ptmx) //nolint:errcheck — EIO on child exit is expected
	return buf.Bytes(), cmd.Wait()
}
