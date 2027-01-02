// The pages this tab has been through, for the phone's back button: an app on an iPhone's home screen has no other.
let trail: string[] = [];

const watching = (path: string) => /^(\/hanime)?\/watch\//.test(path);

/** `back`: the browser moved through its own history, so the page may be one we came from. */
export function visit(path: string, back = false) {
  if (trail.at(-1) === path) return;
  const at = back ? trail.lastIndexOf(path) : -1;
  trail = at >= 0 ? trail.slice(0, at + 1) : [...trail, path];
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
