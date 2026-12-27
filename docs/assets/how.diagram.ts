// How it works: the API module and sdk.yaml go through buf, the plugin and the
// Go backend, which writes the acme-go repository.

import { box, boxWidth, INK, line, SOURCE, svg, zone } from "./kit/diagram.ts";

type Cell = [name: string, note: string];
const api: Cell = ["API module", "+ reference images"];
const cfg: Cell = ["sdk.yaml", "per-SDK options"];
const plugin: Cell = ["protoc-gen-sdk", "lang=go"];
const ir: Cell = ["IR", "services, methods"];
const go: Cell = ["Go backend", "renders the repo"];
const outs: Cell[] = [
  ["protoc-gen-go", "messages, in process"],
  ["protoc-gen-go_gapic", "subprocess, per package"],
  ["facade, docs", "tests, paging, CI"],
];
const repo: Cell = ["acme-go", "the SDK"];

const gaps = [124, 30, 30, 30, 30];
const cols: Cell[][] = [[api, cfg], [plugin], [ir], [go], outs, [repo]];
const w = cols.map((c) => Math.max(...c.map((cell) => boxWidth(...cell))));
const x: number[] = [];
w.reduce((acc, v, i) => ((x[i] = acc), acc + v + (gaps[i] ?? 0)), 20);
const width = x[5] + w[5] + 20;
const mid = 165; // centre line
const rows3 = [mid - 89, mid, mid + 89];
const right = (c: number) => x[c] + w[c];
const at = (c: number, cy: number, cell: Cell, hue: typeof INK) => box(x[c], cy - 28, w[c], hue, ...cell);
const L = (c: number) => x[c] - 2;

export default svg(
  width,
  330,
  "The API module and sdk.yaml go through buf generate into protoc-gen-sdk, which builds the IR and hands it to the Go backend; the backend runs protoc-gen-go and protoc-gen-go_gapic and writes the facade, and all three land in the acme-go repository.",
  zone(x[1] - 16, 30, x[4] - x[1] - 2, 270, "protoc-gen-sdk") +
    at(0, mid, api, SOURCE) +
    at(0, rows3[2], cfg, SOURCE) +
    line(right(0), mid, L(1), mid, "buf generate", { labelX: right(0) + 50 }) +
    line(right(0), rows3[2], L(1), mid) +
    at(1, mid, plugin, INK) +
    line(right(1), mid, L(2), mid) +
    at(2, mid, ir, INK) +
    line(right(2), mid, L(3), mid) +
    at(3, mid, go, INK) +
    outs.map((o, i) => line(right(3), mid, L(4), rows3[i]) + at(4, rows3[i], o, INK) + line(right(4), rows3[i], L(5), mid)).join("") +
    at(5, mid, repo, INK),
);
