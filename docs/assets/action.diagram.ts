// The GitHub Action: an API release dispatches to each SDK repository, which
// regenerates, builds, tests and opens a pull request.

import { box, boxWidth, INK, line, SOURCE, svg, text } from "./kit/diagram.ts";

type Cell = [name: string, note: string];
const api: Cell = ["API repository", "release: buf push"];
const sdks: Cell[] = [
  ["shop-go", "SDK repository"],
  ["shop-node", "SDK repository"],
  ["shop-python", "SDK repository"],
];
const pr: Cell = ["pull request", "CI + sandbox examples"];

const wa = boxWidth(...api);
const ws = Math.max(...sdks.map((c) => boxWidth(...c)));
const wp = boxWidth(...pr);
const xa = 20;
const xs = xa + wa + 190;
const xp = xs + ws + 250;
const mid = 165;
const rows = [mid - 89, mid, mid + 89];

export default svg(
  xp + wp + 20,
  310,
  "An API release dispatches to each SDK repository; each regenerates, builds and tests, and opens a pull request.",
  box(xa, mid - 28, wa, SOURCE, ...api) +
    sdks
      .map(
        (c, i) =>
          line(xa + wa, mid, xs - 2, rows[i]) +
          box(xs, rows[i] - 28, ws, INK, ...c) +
          line(xs + ws, rows[i], xp - 2, mid),
      )
      .join("") +
    text(xa + wa + 95, 40, "sdk/dispatch", "label", "middle") +
    text(xs + ws + 125, 40, "regenerate, build, test", "label", "middle") +
    box(xp, mid - 28, wp, INK, ...pr),
);
