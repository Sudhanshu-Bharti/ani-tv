// The pages this tab has been through, for the phone's back button: an app on an iPhone's home screen has no other.
let trail: string[] = [];
let leaving = false; // for a parent page this tab hasn't been to

const watching = (path: string) => /^(\/hanime)?\/watch\//.test(path);

/** `back`: the browser moved through its own history, so the page may be one we came from. */
export function visit(path: string, back = false) {
  if (!back) leaving = false;
  if (trail.at(-1) === path) return;
  const at = back ? trail.lastIndexOf(path) : -1;
  trail = at >= 0 ? trail.slice(0, at + 1) : [...trail, path];
}

export const leave = () => (leaving = true);

const depthOf = (path: string) => (watching(path) ? 2 : path.startsWith("/show/") ? 1 : 0);

/** Which way the screen moves to get to `path`. Nowhere between tabs, or on the first page. */
export function wayTo(path: string): "deeper" | "back" | "" {
  const here = trail.at(-1);
  if (leaving) return "back";
  const to = depthOf(path);
  if (!here || here === path || !to) return "";
  return to < depthOf(here) ? "back" : "deeper";
}

/** How far back the last page is, past every episode when leaving the player. 0 when this tab started here. */
export function stepsBack() {
  const here = trail.length - 1;
  let to = here - 1;
  if (watching(trail[here] ?? "")) while (to >= 0 && watching(trail[to])) to--;
  return to < 0 ? 0 : here - to;
}

/** Where back goes when there is nothing to go back to. */
export function parentOf(path: string) {
  const show = path.match(/^\/watch\/(\d+)/);
  return show ? `/show/${show[1]}` : path.startsWith("/hanime") ? "/hanime" : "/";
}
