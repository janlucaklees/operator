/**
 * Per-command terminal-state model — a minimal virtual terminal that interprets
 * the CSI sequences real CLI tools rely on for progress bars/spinners (cursor
 * movement, erase-in-line, carriage-return overwrites) so the live multi-window
 * UI can reconstruct what a real terminal would actually show. Port of the Go
 * implementation's `internal/ui/windowset.go` window model.
 *
 * Simplification vs. a full VT100 emulator: `cursorCol` is a row-string index
 * rather than a true visual column, and SGR (color) sequences are spliced into
 * the row string in place (advancing the index past them) rather than tracked
 * in a separate per-cell attribute grid. Printable-character writes and
 * erase-in-line are exact under this model; only cursor-relative movement
 * (CSI `C`/`D`) after a colored write is a visual-column approximation — an
 * acceptable trade-off for a live progress display, where that combination is
 * rare in practice.
 */

const ESC = "\x1b";

export type WindowStatus =
  "pending" | "running" | "passed" | "failed" | "skipped";

interface ParsedEscape {
  kind: "csi" | "osc" | "other";
  params: string;
  final: string;
  next: number;
}

export class Window {
  readonly id: string;
  readonly label: string;
  readonly cmd: string[];
  readonly cwd: string;

  status: WindowStatus = "pending";
  exitCode: number | null = null;
  startedAt: number | null = null;
  finishedAt: number | null = null;

  private rows: string[] = [""];
  private cursorRow = 0;
  private cursorCol = 0;
  private carry = "";
  private rawChunks: string[] = [];

  constructor(id: string, label: string, cmd: string[], cwd: string) {
    this.id = id;
    this.label = label;
    this.cmd = cmd;
    this.cwd = cwd;
  }

  feed(chunk: string): void {
    this.rawChunks.push(chunk);
    const data = this.carry + chunk;
    this.carry = "";
    let i = 0;
    while (i < data.length) {
      const ch = data[i]!;
      if (ch === ESC) {
        const parsed = this.tryParseEscape(data, i);
        if (parsed === null) {
          this.carry = data.slice(i);
          break;
        }
        this.applyEscape(parsed);
        i = parsed.next;
        continue;
      }
      if (ch === "\n") {
        this.cursorRow++;
        this.cursorCol = 0;
        this.ensureRow(this.cursorRow);
        i++;
        continue;
      }
      if (ch === "\r") {
        this.cursorCol = 0;
        i++;
        continue;
      }
      if (ch === "\b") {
        this.cursorCol = Math.max(0, this.cursorCol - 1);
        i++;
        continue;
      }
      this.writeChar(ch);
      i++;
    }
  }

  /** Complete, unmodified output as received — used for JSON/XML structured output. */
  fullOutput(): string {
    return Window.stripAnsi(this.rawChunks.join(""));
  }

  /** Reconstructed terminal lines (SGR codes embedded), most recent last. */
  visibleLines(maxLines?: number): string[] {
    if (maxLines === undefined) return this.rows;
    return this.rows.slice(-maxLines);
  }

  /** All reconstructed lines joined, SGR codes preserved — for redisplay on a real terminal (e.g. the failure dump). */
  coloredText(): string {
    return this.rows.join("\n");
  }

  /** All reconstructed lines joined, colors stripped — for non-TTY/plain-text display or logging. */
  plainText(): string {
    return Window.stripAnsi(this.coloredText());
  }

  static stripAnsi(text: string): string {
    // ESC [ ... final-byte (CSI), or ESC ] ... (BEL|ESC\) (OSC), or any other ESC + 1 byte.
    return text.replace(
      /\x1b\[[0-9;?]*[a-zA-Z]|\x1b\][^\x07]*(\x07|\x1b\\)|\x1b./g,
      "",
    );
  }

  private ensureRow(row: number): void {
    while (this.rows.length <= row) this.rows.push("");
  }

  private writeChar(ch: string): void {
    this.ensureRow(this.cursorRow);
    const row = this.rows[this.cursorRow]!;
    if (this.cursorCol >= row.length) {
      this.rows[this.cursorRow] = row.padEnd(this.cursorCol, " ") + ch;
    } else {
      this.rows[this.cursorRow] =
        row.slice(0, this.cursorCol) + ch + row.slice(this.cursorCol + 1);
    }
    this.cursorCol++;
  }

  /**
   * Inserts raw (visually zero-width, e.g. SGR) bytes at the cursor and advances
   * the cursor past them, so `cursorCol` stays a valid string index into the row
   * even though it no longer tracks visual column count exactly once SGR codes
   * are present on a row. This is what avoids a subsequent printable character
   * write clobbering the escape bytes just inserted.
   */
  private insertRaw(text: string): void {
    this.ensureRow(this.cursorRow);
    const row = this.rows[this.cursorRow]!;
    this.rows[this.cursorRow] =
      row.slice(0, this.cursorCol) + text + row.slice(this.cursorCol);
    this.cursorCol += text.length;
  }

  private eraseInLine(mode: number): void {
    this.ensureRow(this.cursorRow);
    const row = this.rows[this.cursorRow]!;
    if (mode === 1)
      this.rows[this.cursorRow] =
        " ".repeat(this.cursorCol) + row.slice(this.cursorCol);
    else if (mode === 2) this.rows[this.cursorRow] = "";
    else this.rows[this.cursorRow] = row.slice(0, this.cursorCol);
  }

  private applyEscape(parsed: ParsedEscape): void {
    if (parsed.kind !== "csi") return;
    const n =
      parsed.params === ""
        ? undefined
        : Number.parseInt(parsed.params.split(";")[0] ?? "", 10);
    switch (parsed.final) {
      case "A":
        this.cursorRow = Math.max(0, this.cursorRow - (n ?? 1));
        break;
      case "B":
        this.cursorRow += n ?? 1;
        this.ensureRow(this.cursorRow);
        break;
      case "C":
        this.cursorCol += n ?? 1;
        break;
      case "D":
        this.cursorCol = Math.max(0, this.cursorCol - (n ?? 1));
        break;
      case "K":
        this.eraseInLine(n ?? 0);
        break;
      case "m":
        this.insertRaw(ESC + "[" + parsed.params + "m");
        break;
      default:
        break; // unsupported CSI final byte (e.g. cursor-position "H", erase-display "J") — ignored, not fatal
    }
  }

  private tryParseEscape(data: string, start: number): ParsedEscape | null {
    if (start + 1 >= data.length) return null;
    const marker = data[start + 1];
    if (marker === "[") {
      let j = start + 2;
      while (j < data.length && !isFinalByte(data[j]!)) j++;
      if (j >= data.length) return null;
      return {
        kind: "csi",
        params: data.slice(start + 2, j),
        final: data[j]!,
        next: j + 1,
      };
    }
    if (marker === "]") {
      let j = start + 2;
      while (j < data.length) {
        if (data[j] === "\x07")
          return { kind: "osc", params: "", final: "", next: j + 1 };
        if (data[j] === ESC && data[j + 1] === "\\")
          return { kind: "osc", params: "", final: "", next: j + 2 };
        j++;
      }
      return null;
    }
    if (start + 1 >= data.length) return null;
    return { kind: "other", params: "", final: "", next: start + 2 };
  }
}

function isFinalByte(ch: string): boolean {
  const code = ch.charCodeAt(0);
  return code >= 0x40 && code <= 0x7e;
}
