import { describe, expect, test } from "bun:test";
import { Window } from "./window";

function feedChunks(w: Window, ...chunks: string[]): void {
  for (const c of chunks) w.feed(c);
}

describe("Window", () => {
  test("plain sequential lines round-trip", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    feedChunks(w, "line1\nline2\n");
    expect(w.plainText()).toBe("line1\nline2\n");
  });

  test("escape sequence split across feed chunks is not corrupted", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    // Split "\x1b[31m" (SGR red) across two feed() calls, mid-sequence.
    feedChunks(w, "\x1b[", "31mHello\x1b[0m\n");
    expect(w.plainText()).toBe("Hello\n");
    expect(w.coloredText()).toContain("\x1b[31m");
  });

  test("carriage return overwrites the current line (progress-bar pattern)", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    feedChunks(w, "Progress: 50%\rProgress: 100%\n");
    expect(w.plainText()).toBe("Progress: 100%\n");
  });

  test("cursor-up + erase-in-line redraws a multi-line progress display in place", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    feedChunks(w, "task1 running\ntask2 running\n");
    // Move up 2 lines, erase + rewrite each.
    feedChunks(w, "\x1b[2A\x1b[2Ktask1 done\n\x1b[2Ktask2 done\n");
    expect(w.plainText()).toBe("task1 done\ntask2 done\n");
  });

  test("erase-in-line modes: to-end, to-start, whole-line", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    feedChunks(w, "abcdef");
    feedChunks(w, "\x1b[3D\x1b[0K"); // cursor back 3 (col 3), erase to end
    expect(w.plainText()).toBe("abc");

    const w2 = new Window("b", "b", ["echo"], "/tmp");
    feedChunks(w2, "abcdef");
    feedChunks(w2, "\x1b[3D\x1b[1K"); // erase from start to cursor (col 3)
    expect(w2.plainText()).toBe("   def");

    const w3 = new Window("c", "c", ["echo"], "/tmp");
    feedChunks(w3, "abcdef");
    feedChunks(w3, "\x1b[2K"); // erase whole line
    expect(w3.plainText()).toBe("");
  });

  test("SGR sequences are stripped from plainText but preserved in coloredText", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    feedChunks(w, "\x1b[32mgreen\x1b[0m and \x1b[31mred\x1b[0m\n");
    expect(w.plainText()).toBe("green and red\n");
    expect(w.coloredText()).toContain("\x1b[32m");
    expect(w.coloredText()).toContain("\x1b[31m");
  });

  test("fullOutput returns raw received bytes with ANSI stripped", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    feedChunks(w, "\x1b[32mok\x1b[0m\n");
    expect(w.fullOutput()).toBe("ok\n");
  });

  test("backspace moves the cursor back without deleting", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    feedChunks(w, "abc\bX");
    expect(w.plainText()).toBe("abX");
  });

  test("incomplete OSC sequence at end of chunk is carried over, not emitted as garbage", () => {
    const w = new Window("a", "a", ["echo"], "/tmp");
    feedChunks(w, "before\x1b]0;title", "\x07after\n");
    expect(w.plainText()).toBe("beforeafter\n");
  });
});
