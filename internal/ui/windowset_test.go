package ui

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// feedChunks pushes each chunk through window.feed the way the PTY read loop
// does, so escape sequences and \r\n pairs can straddle chunk boundaries.
func feedChunks(w *window, chunks ...string) {
	for _, c := range chunks {
		w.feed([]byte(c))
	}
}

func TestWindowFeed(t *testing.T) {
	cases := []struct {
		name   string
		chunks []string
		want   []string
	}{
		{
			name:   "plain lines",
			chunks: []string{"one\r\ntwo\r\n"},
			want:   []string{"one", "two"},
		},
		{
			name: "prettier progress: erase-line then cursor-to-column-1",
			// prettier on a TTY prints each checked filename, then erases it
			// in place (CSI 2K = erase entire line, CSI 1G = cursor to column
			// 1) before printing the next one. Only [warn] lines end with \n.
			chunks: []string{"a.ts\x1b[2K\x1b[1Gb.ts\x1b[2K\x1b[1G[warn] b.ts\r\n"},
			want:   []string{"[warn] b.ts"},
		},
		{
			name:   "prettier progress: cursor-to-column-1 then erase-line",
			chunks: []string{"a.ts\x1b[1G\x1b[2Kb.ts\x1b[1G\x1b[2K[warn] b.ts\r\n"},
			want:   []string{"[warn] b.ts"},
		},
		{
			name:   "carriage return with erase-to-end",
			chunks: []string{"a.ts\r\x1b[Kb.ts\r\x1b[K[warn] b.ts\r\n"},
			want:   []string{"[warn] b.ts"},
		},
		{
			name:   "carriage return overwrite",
			chunks: []string{"tick 1\rtick 2\rtick 3\r\n"},
			want:   []string{"tick 3"},
		},
		{
			name: "crlf split across chunks",
			// A PTY converts \n to \r\n; when the pair is split across two
			// reads the line must survive, not be treated as an overwrite.
			chunks: []string{"tick\r", "\nnext\r\n"},
			want:   []string{"tick", "next"},
		},
		{
			name:   "escape sequence split across chunks",
			chunks: []string{"a.ts\x1b[2", "K\x1b[1Gb.ts\r\n"},
			want:   []string{"b.ts"},
		},
		{
			name: "cursor up redraws previous lines",
			chunks: []string{
				"l1\r\nl2\r\nl3\r\n",
				"\x1b[3Aa1\r\na2\r\na3\r\n",
			},
			want: []string{"a1", "a2", "a3"},
		},
		{
			name:   "colors are preserved",
			chunks: []string{"\x1b[31mred\x1b[0m\r\nplain\r\n"},
			want:   []string{"\x1b[31mred\x1b[0m", "plain"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &window{}
			feedChunks(w, tc.chunks...)
			got := append([]string{}, w.lines...)
			if w.partial != "" {
				got = append(got, w.partial)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("lines mismatch\n got: %q\nwant: %q", got, tc.want)
			}
		})
	}
}

// JSON output must reflect the terminal's final visible state, not the raw byte
// stream. Commands that overwrite lines using \r (e.g. prettier progress output)
// should only contribute their final lines to the JSON "output" field.
func TestJSONOutputContainsOnlyFinalLines(t *testing.T) {
	w := &window{cmd: exec.Command("sh"), status: winDone}
	// Simulate progress lines overwritten via \r, followed by a final report line.
	feedChunks(w, "progress1\rprogress2\rfinal result\n")
	w.flush()

	var buf bytes.Buffer
	ws := &WindowSet{out: &buf}
	ws.SetFormat(FormatJSON)
	ws.windows = []*window{w}
	ws.strategy.write(&buf, ws.windows)

	type jsonCmd struct {
		Output string `json:"output"`
	}
	var got struct {
		Commands []jsonCmd `json:"commands"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\nraw: %s", err, buf.String())
	}
	if len(got.Commands) != 1 {
		t.Fatalf("want 1 command entry, got %d", len(got.Commands))
	}
	output := got.Commands[0].Output
	if strings.Contains(output, "progress1") || strings.Contains(output, "progress2") {
		t.Errorf("JSON output contains overwritten progress lines: %q", output)
	}
	if !strings.Contains(output, "final result") {
		t.Errorf("JSON output missing final line: %q", output)
	}
}

// XML output must reflect the terminal's final visible state with lines
// overwritten with \r not appearing in the <stdout> element.
func TestXMLOutputContainsOnlyFinalLines(t *testing.T) {
	w := &window{cmd: exec.Command("sh"), status: winDone}
	feedChunks(w, "progress1\rprogress2\rfinal result\n")
	w.flush()

	var buf bytes.Buffer
	ws := &WindowSet{out: &buf}
	ws.SetFormat(FormatXML)
	ws.windows = []*window{w}
	ws.strategy.write(&buf, ws.windows)

	output := buf.String()
	if strings.Contains(output, "progress1") || strings.Contains(output, "progress2") {
		t.Errorf("XML output contains overwritten progress lines: %q", output)
	}
	if !strings.Contains(output, "final result") {
		t.Errorf("XML output missing final line: %q", output)
	}
}

// A redraw must move the cursor up by the number of terminal rows the previous
// frame occupied, counting lines that wrap at the terminal width as multiple
// rows — otherwise stale frames are left behind on the screen.
func TestRedrawAccountsForWrappedLines(t *testing.T) {
	var buf bytes.Buffer
	ws := &WindowSet{out: &buf, width: func() int { return 20 }}
	ws.windows = []*window{{
		label:  "c", // header "> Running c": 1 row at width 20
		status: winFailed,
		lines:  []string{strings.Repeat("x", 30)}, // 2 spaces indent + 30 chars: 2 rows
	}}

	ws.redraw()
	if ws.rendered != 3 {
		t.Fatalf("rendered = %d rows, want 3 (1 header + 2 wrapped)", ws.rendered)
	}

	buf.Reset()
	ws.redraw()
	if !strings.HasPrefix(buf.String(), "\033[3A") {
		t.Fatalf("second redraw should move up 3 rows, got %q", buf.String()[:10])
	}
}

// Live-view lines longer than the terminal are truncated so they never wrap.
func TestRunningViewTruncatesToTerminalWidth(t *testing.T) {
	var buf bytes.Buffer
	ws := &WindowSet{out: &buf, width: func() int { return 20 }}
	ws.windows = []*window{{status: winRunning, lines: []string{strings.Repeat("x", 100)}}}

	ws.redraw()
	if ws.rendered != 1 {
		t.Fatalf("rendered = %d rows, want 1", ws.rendered)
	}
	for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		if w := len([]rune(StripANSI(line))); w > 20 {
			t.Fatalf("line width %d exceeds terminal width 20: %q", w, line)
		}
	}
}
