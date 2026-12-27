// sdk's mark: the API (yellow) wrapped on four sides by its SDKs (ink): the package you ship, with the schema at its core.

import { bar, INK, logo, MESSAGING, SOURCE } from "./kit/diagram.ts";

// Four ink pills form a diamond around the schema; each is turned about its own centre.
const side = (dx: -1 | 1, dy: -1 | 1): string => {
  const [cx, cy, length] = [128 + dx * 52, 128 + dy * 52, 120];
  return bar(cx - length / 2, cy - 15, length, 30, INK, dx * dy > 0 ? -45 : 45, cx, cy);
};

export default logo("sdk", side(-1, -1) + side(1, -1) + side(-1, 1) + side(1, 1) + bar(88, 113, 80, 30, SOURCE));
