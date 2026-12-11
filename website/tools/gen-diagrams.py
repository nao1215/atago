#!/usr/bin/env python3
"""Regenerate the diagrams under doc/img/diagrams/ as plain SVG.

The website loads no third-party script, so a diagram cannot be Mermaid
rendered in the browser; it is drawn here instead and committed, like the
GIFs under doc/img. Hugo mounts doc/img at /img, so a page embeds
/img/diagrams/<name>.svg. Each SVG follows the reader's light or dark theme
through its own prefers-color-scheme rule. Refresh from the repository root:

    python3 website/tools/gen-diagrams.py
"""

from __future__ import annotations

import html
import pathlib

OUT = pathlib.Path(__file__).resolve().parents[2] / "doc" / "img" / "diagrams"

STYLE = """
text { font-family: system-ui, -apple-system, "Segoe UI", sans-serif; font-size: 14px; fill: #1f2328; }
text.small { font-size: 12px; fill: #59636e; }
text.mono { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 13px; }
rect.n { fill: #f6f8fa; stroke: #d1d9e0; }
rect.a { fill: #f3effe; stroke: #7c3aed; }
rect.ok { fill: #dafbe1; stroke: #1a7f37; }
rect.ng { fill: #ffebe9; stroke: #cf222e; }
path.e, line.e { fill: none; stroke: #59636e; stroke-width: 1.5; }
line.life { stroke: #d1d9e0; stroke-width: 1.5; stroke-dasharray: 4 4; }
polygon.h { fill: #59636e; }
g.actor circle, g.actor path { fill: none; stroke: #1f2328; stroke-width: 1.6; }
@media (prefers-color-scheme: dark) {
  text { fill: #e6edf3; }
  text.small { fill: #9198a1; }
  rect.n { fill: #161b22; stroke: #30363d; }
  rect.a { fill: #231a3a; stroke: #a78bfa; }
  rect.ok { fill: #0f2a19; stroke: #3fb950; }
  rect.ng { fill: #3a1418; stroke: #f85149; }
  path.e, line.e { stroke: #9198a1; }
  line.life { stroke: #30363d; }
  polygon.h { fill: #9198a1; }
  g.actor circle, g.actor path { stroke: #e6edf3; }
}
"""


class Svg:
    def __init__(self, w: int, h: int, title: str):
        self.w, self.h, self.title = w, h, title
        self.parts: list[str] = []

    def box(self, x, y, w, h, lines, kind="n", mono=False):
        self.parts.append(f'<rect class="{kind}" x="{x}" y="{y}" width="{w}" height="{h}" rx="8"/>')
        step = 18
        top = y + h / 2 - (len(lines) - 1) * step / 2 + 5
        for i, line in enumerate(lines):
            small = line.startswith("~")
            text = line[1:] if small else line
            cls = "small" if small else ("mono" if mono and i == 0 else "")
            attr = f' class="{cls}"' if cls else ""
            self.parts.append(
                f'<text{attr} x="{x + w / 2}" y="{top + i * step}" text-anchor="middle">{html.escape(text)}</text>'
            )

    def arrow(self, points, label=None, label_at=None, anchor="middle"):
        d = "M" + " L".join(f"{px} {py}" for px, py in points)
        self.parts.append(f'<path class="e" d="{d}"/>')
        (x1, y1), (x2, y2) = points[-2], points[-1]
        if x2 > x1:
            head = f"{x2},{y2} {x2 - 8},{y2 - 5} {x2 - 8},{y2 + 5}"
        elif x2 < x1:
            head = f"{x2},{y2} {x2 + 8},{y2 - 5} {x2 + 8},{y2 + 5}"
        elif y2 > y1:
            head = f"{x2},{y2} {x2 - 5},{y2 - 8} {x2 + 5},{y2 - 8}"
        else:
            head = f"{x2},{y2} {x2 - 5},{y2 + 8} {x2 + 5},{y2 + 8}"
        self.parts.append(f'<polygon class="h" points="{head}"/>')
        if label:
            lx, ly = label_at
            self.parts.append(
                f'<text class="small" x="{lx}" y="{ly}" text-anchor="{anchor}">{html.escape(label)}</text>'
            )

    def text(self, x, y, s, cls="", anchor="middle"):
        attr = f' class="{cls}"' if cls else ""
        self.parts.append(f'<text{attr} x="{x}" y="{y}" text-anchor="{anchor}">{html.escape(s)}</text>')

    def person(self, x, y, label):
        """A UML actor: a stick figure with its name beside it."""
        self.parts.append(
            f'<g class="actor"><circle cx="{x}" cy="{y + 7}" r="6"/>'
            f'<path d="M{x} {y + 13} L{x} {y + 30} M{x - 11} {y + 19} L{x + 11} {y + 19} '
            f'M{x} {y + 30} L{x - 9} {y + 44} M{x} {y + 30} L{x + 9} {y + 44}"/></g>'
        )
        self.text(x + 18, y + 30, label, "", "start")

    def line(self, x1, y1, x2, y2, cls="life"):
        self.parts.append(f'<line class="{cls}" x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}"/>')

    def render(self) -> str:
        body = "\n".join(self.parts)
        return (
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {self.w} {self.h}" '
            f'width="{self.w}" height="{self.h}" role="img" aria-label="{html.escape(self.title)}">\n'
            f"<title>{html.escape(self.title)}</title>\n<style>{STYLE}</style>\n{body}\n</svg>\n"
        )


def sequence(title, actors, messages, width=820) -> Svg:
    """A sequence diagram: who sends what to whom, top to bottom.

    actors: (name, lines, kind, mono). messages: (from, to, label); a message
    from an actor to itself is a note on its lifeline (something it does alone).
    """
    step, top = 50, 70
    height = top + 30 + step * len(messages)
    s = Svg(width, height, title)
    n = len(actors)
    margin = 110
    xs = {name: margin + i * (width - 2 * margin) / (n - 1) for i, (name, *_rest) in enumerate(actors)}
    for name, lines, kind, mono in actors:
        x = xs[name]
        if kind == "person":
            s.person(x, 6, lines[0])
        else:
            s.box(x - 85, 10, 170, 44, lines, kind, mono)
        s.line(x, 54, x, height - 10)
    y = top + 25
    for src, dst, label in messages:
        if src == dst:
            x = xs[src]
            w = max(160, 7 * len(label) + 24)
            s.box(x - w / 2, y - 16, w, 30, [label], "n")
        else:
            x1, x2 = xs[src], xs[dst]
            s.arrow([(x1, y), (x2, y)], label, ((x1 + x2) / 2, y - 8))
        y += step
    return s


def run_flow() -> Svg:
    return sequence(
        "How a run works: a user starts atago run, atago runs the CLI under test in a temporary directory per scenario, checks what it did, and reports",
        [
            ("you", ["User"], "person", False),
            ("atago", ["atago"], "a", False),
            ("bin", ["CLI under test"], "n", False),
        ],
        [
            ("you", "atago", "atago run ./specs"),
            ("atago", "atago", "reads the specs, makes a temp dir per scenario"),
            ("atago", "bin", "runs it there (run, pty, services)"),
            ("bin", "atago", "exit code, output, files, screen"),
            ("atago", "atago", "checks them against the spec"),
            ("atago", "you", "report (console, junit, json, gha, tap) and exit code"),
        ],
    )


def record_loop() -> Svg:
    return sequence(
        "Recording a spec: a user runs atago record, which runs the CLI under test once and writes a spec; the user tightens its checks, and atago run replays it as a test",
        [
            ("you", ["User"], "person", False),
            ("atago", ["atago"], "a", False),
            ("tool", ["CLI under test"], "n", False),
        ],
        [
            ("you", "atago", "atago record -- mytool convert input.txt"),
            ("atago", "tool", "runs it once"),
            ("tool", "atago", "exit code, output, files"),
            ("atago", "you", "writes mytool.atago.yaml"),
            ("you", "you", "tighten the checks"),
            ("you", "atago", "atago run mytool.atago.yaml"),
            ("atago", "tool", "runs it again"),
            ("atago", "you", "PASSED, or FAILED with a diff"),
        ],
    )


def expect_fail() -> Svg:
    s = Svg(820, 250, "A scenario marked expect_fail: a failure is XFAIL and keeps the run green, a pass is XPASS and turns the run red, an execution error stays an error")
    s.box(10, 95, 190, 60, ["scenario with", "expect_fail:"], "a")
    rows = [
        (25, "it fails", ["XFAIL", "~the run stays green"], "ok", None),
        (105, "it passes", ["XPASS", "~the run turns red"], "ng", ["remove expect_fail:", "~it now guards the fix"]),
        (185, "execution error", ["ERROR", "~the run turns red"], "ng", None),
    ]
    for y, label, lines, kind, extra in rows:
        cy = y + 25
        s.arrow([(200, 125), (230, 125), (230, cy), (360, cy)], label, (238, cy - 6), "start")
        s.box(360, y, 180, 50, lines, kind)
        if extra:
            s.arrow([(540, cy), (590, cy)])
            s.box(590, y, 220, 50, extra, "n")
    return s


def retry() -> Svg:
    s = Svg(960, 200, "Retries: --retry-failed runs a failed scenario again; one that passes only on a retry is FLAKY and fails the run unless --allow-flaky is given")
    s.box(10, 70, 150, 56, ["a scenario fails"], "n")
    s.box(200, 70, 200, 56, ["--retry-failed N", "~runs it again in a fresh dir"], "a", True)
    s.arrow([(160, 98), (200, 98)])
    s.box(530, 20, 150, 50, ["FLAKY", "~passed on a retry"], "n")
    s.box(530, 130, 150, 50, ["FAILED", "~failed every time"], "ng")
    s.arrow([(400, 98), (425, 98), (425, 45), (530, 45)], "passes", (433, 38), "start")
    s.arrow([(400, 98), (425, 98), (425, 155), (530, 155)], "still fails", (433, 148), "start")
    s.box(740, 0, 210, 40, ["the run fails"], "ng")
    s.box(740, 50, 210, 40, ["--allow-flaky: the run passes"], "ok")
    s.arrow([(680, 45), (710, 45), (710, 20), (740, 20)])
    s.arrow([(710, 45), (710, 70), (740, 70)])
    s.arrow([(680, 155), (740, 155)])
    s.box(740, 135, 210, 40, ["the run fails"], "ng")
    return s


def pty_session() -> Svg:
    s = Svg(720, 330, "A pty step: atago waits for the prompt with expect, types with send, and checks the screen after the program exits")
    left, right = 180, 560
    s.box(left - 90, 10, 180, 40, ["atago"], "a")
    s.box(right - 110, 10, 220, 40, ["mytool init", "~in a pseudo-terminal"], "n", True)
    s.line(left, 50, left, 320)
    s.line(right, 50, right, 320)
    steps = [
        ("r", 'prints "Project name:"', "expect: \"Project name:\""),
        ("l", 'types "demo" and Enter', "send: \"demo\\n\""),
        ("r", 'prints "created demo/"', "expect: \"created demo/\""),
        ("r", "exits with code 0", "assert: exit_code: 0"),
    ]
    y = 90
    for side, msg, yaml in steps:
        if side == "r":
            s.arrow([(right, y), (left, y)], msg, ((left + right) / 2, y - 8))
        else:
            s.arrow([(left, y), (right, y)], msg, ((left + right) / 2, y - 8))
        s.text(left - 12, y + 4, yaml, "mono", "end")
        y += 60
    return s


DIAGRAMS = {
    "run-flow": run_flow,
    "record-loop": record_loop,
    "expect-fail": expect_fail,
    "retry": retry,
    "pty-session": pty_session,
}


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    for name, build in DIAGRAMS.items():
        (OUT / f"{name}.svg").write_text(build().render(), encoding="utf-8")
        print(f"wrote {OUT / name}.svg")


if __name__ == "__main__":
    main()
