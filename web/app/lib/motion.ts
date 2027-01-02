/** Small movements that answer a touch. They only use transform and opacity, and none of them run for people who ask for less motion. */
const EASE = "cubic-bezier(0.2, 0.8, 0.2, 1)";
const calm = () => matchMedia("(prefers-reduced-motion: reduce)").matches;

/** An icon that has just changed lands like a stamp. */
export function stamp(el: Element | null | undefined) {
  if (!calm()) el?.animate([{ transform: "scale(1.7) rotate(-14deg)", opacity: 0.3 }, { transform: "none", opacity: 1 }], { duration: 260, easing: EASE });
}

/** A show just saved drops from its button into My list. */
export function toss(cover: string, from: Element) {
  const to = document.querySelector('.menu a[href="/list"]');
  if (calm() || !cover || !to) return;
  const a = from.getBoundingClientRect(), b = to.getBoundingClientRect();
  if (b.bottom <= 0) return; // scrolled away
  const img = Object.assign(new Image(), { src: cover, alt: "", className: "tossed" });
  const at = (r: DOMRect) => [r.x + r.width / 2, r.y + r.height / 2];
  const [x, y] = at(a), [toX, toY] = at(b);
  const over = Math.min(y, toY) - 70;
  document.body.append(img);
  const flight = img.animate(
    [
      { transform: `translate(${x}px, ${y}px) scale(0.4)`, opacity: 0, easing: "cubic-bezier(0.2, 0.7, 0.4, 1)" },
      { transform: `translate(${x + (toX - x) * 0.4}px, ${Math.max(over, 50)}px) scale(1) rotate(-6deg)`, opacity: 1, offset: 0.45, easing: "cubic-bezier(0.5, 0, 0.9, 0.5)" },
      { transform: `translate(${toX}px, ${toY}px) scale(0.25) rotate(4deg)`, opacity: 0.6 },
    ],
    { duration: 620 },
  );
  flight.finished.catch(() => {}).finally(() => {
    img.remove();
    to.animate([{ transform: "none" }, { transform: "translateY(3px) scale(0.94)" }, { transform: "none" }], { duration: 280, easing: EASE });
  });
}

/** Takes one thing out of a row: it goes, then the rest slide into its place. */
export async function takeOut(el: HTMLElement | null, remove: () => void) {
  if (!el?.parentElement || calm()) return remove();
  const rest = [...el.parentElement.children].filter((c) => c !== el);
  await el.animate([{ transform: "none", opacity: 1 }, { transform: "scale(0.94) translateY(-10px)", opacity: 0 }], { duration: 170, easing: "ease-in", fill: "forwards" }).finished.catch(() => {});
  const before = rest.map((c) => c.getBoundingClientRect());
  remove();
  await null; // React has taken it off the page by now
  const after = rest.map((c) => c.getBoundingClientRect());
  rest.forEach((c, i) => {
    const x = before[i].x - after[i].x, y = before[i].y - after[i].y;
    if (c.isConnected && (x || y)) c.animate([{ transform: `translate(${x}px, ${y}px)` }, { transform: "none" }], { duration: 320, easing: EASE });
  });
}

/** The lights come on, or go out, from the switch. */
export function spread(from: Element | null, change: () => void) {
  const root = document.documentElement;
  if (!from || calm() || !document.startViewTransition || root.dataset.way) return change();
  const r = from.getBoundingClientRect(), x = r.x + r.width / 2, y = r.y + r.height / 2;
  const far = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
  root.dataset.flip = "";
  const turn = document.startViewTransition(change);
  turn.ready
    .then(() => root.animate({ clipPath: [`circle(0 at ${x}px ${y}px)`, `circle(${far}px at ${x}px ${y}px)`] }, { duration: 420, easing: "cubic-bezier(0.4, 0, 0.3, 1)", pseudoElement: "::view-transition-new(root)" }))
    .catch(() => {}); // another one took over, or the tab is hidden: the lights have changed all the same
  turn.finished.catch(() => {}).finally(() => delete root.dataset.flip);
}
