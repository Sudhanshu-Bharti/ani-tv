"use client";

import { ViewTransition, useCallback, useEffect, useRef, useState, type CSSProperties, type PointerEvent } from "react";
import type { Media } from "../lib/types";
import { coverOf, scoreOf, smaller, titleOf } from "../lib/media";
import { STEP, land, offset, pose, spineTitle, stand } from "../lib/shelf";
import { useLibrary } from "../lib/use-library";

const COPIES = 2; // so the loop's seam stays off screen
const SHOWN = 18; // tapes either side drawn before scripts are here, enough for a wide screen

/** A looping shelf of tapes. `at` counts tapes turned and may run past either end. */
export function Shelf({ shows, at, onTurn, onOpen }: { shows: Media[]; at: number; onTurn: (at: number) => void; onOpen: () => void }) {
  const stage = useRef<HTMLDivElement>(null);
  const engine = useRef({ now: shows[0].id > 0 ? at : at - 5, speed: 0, target: at, frame: 0, before: 0, hover: -1, lift: [] as number[], worn: [] as Record<string, string>[], tiltX: 0, tiltY: 0, mouseX: 0, mouseY: 0, dragging: false });
  const drag = useRef<{ x: number; from: number; moved: boolean; lastX: number; time: number; speed: number } | null>(null);
  const count = shows.length * COPIES;
  const blank = shows[0].id <= 0;
  const { ready } = useLibrary(); // false only in the page the server sent
  const [start] = useState(at); // where the page is drawn with the tapes; from there on the engine moves them
  // How many tapes either side have their covers. Few until scripts are here, so the open one comes first.
  const [near, setNear] = useState(3);

  const wake = useCallback(() => {
    const e = engine.current;
    if (e.frame) return;
    const calm = matchMedia("(prefers-reduced-motion: reduce)").matches;
    e.before = performance.now();
    let left = 0, right = 0; // the screen's edges, in tape heights from the open tape
    const step = (time: number) => {
      const el = stage.current;
      if (!el) return;
      const dt = Math.min((time - e.before) / 1000, 0.05);
      e.before = time;
      const ease = (k: number) => (calm ? 1 : 1 - Math.exp(-k * dt));
      const tapes = el.children as HTMLCollectionOf<HTMLElement>;
      if (!right) {
        // once a run: measuring each frame makes the browser lay the page out again
        const H = el.offsetHeight, centre = el.getBoundingClientRect().left;
        left = -centre / H - 0.5;
        right = (innerWidth - centre) / H + 0.5;
      }
      // A critically damped spring: starts gently, never overshoots.
      const pull = e.dragging ? 30 : 7.5, gap = e.now - e.target, decay = Math.exp(-pull * dt);
      const kick = (e.speed + pull * gap) * dt;
      let moving = !calm && Math.abs(gap) + Math.abs(e.speed) > 0.001;
      e.now = moving ? e.target + (gap + kick) * decay : e.target;
      e.speed = moving ? (e.speed - pull * kick) * decay : 0;
      const tiltX = calm ? 0 : e.mouseY * -5, tiltY = calm ? 0 : e.mouseX * 8;
      e.tiltX += (tiltX - e.tiltX) * ease(7);
      e.tiltY += (tiltY - e.tiltY) * ease(7);
      moving ||= Math.abs(tiltX - e.tiltX) + Math.abs(tiltY - e.tiltY) > 0.02;

      for (let i = 0; i < tapes.length; i++) {
        const r = offset(i, e.now, tapes.length);
        const { open, x } = pose(r);
        const lift = i === e.hover && open < 0.5 ? 1 : 0;
        e.lift[i] = (e.lift[i] ?? 0) + (lift - (e.lift[i] ?? 0)) * ease(12);
        moving ||= Math.abs(lift - e.lift[i]) > 0.005;
        const style = tapes[i].style;
        const seen = x > left && x < right;
        style.display = seen ? "block" : "none"; // gone, not just unseen: a new colour restyles whatever is there
        if (!seen) continue;
        const wear = stand(r, e.lift[i], e.tiltX, e.tiltY), worn = e.worn[i] ?? {};
        for (const name in wear) if (wear[name] !== worn[name]) style.setProperty(name, wear[name]); // setting a shade restyles the whole tape
        e.worn[i] = wear;
      }
      e.frame = moving ? requestAnimationFrame(step) : 0;
    };
    e.frame = requestAnimationFrame(step);
  }, []);

  // Blank tapes hold still. The shelf spins in once the covers it will pass are ready to draw.
  useEffect(() => {
    const e = engine.current;
    let stale = false;
    const go = () => {
      if (stale) return;
      e.target = at;
      wake();
    };
    if (blank) {
      e.target = e.now;
      wake();
    } else if (e.target !== at && Math.abs(e.now - at) > 4.9) {
      const passing = Array.from(stage.current!.children).filter((_, i) => Math.abs(offset(i, at - 2, count)) <= 4);
      const covers = passing.flatMap((el) => Array.from(el.querySelectorAll("img"), (img) => img.decode().catch(() => {})));
      Promise.race([Promise.all(covers), new Promise((r) => setTimeout(r, 1500))]).then(go);
    } else go();
    return () => {
      stale = true;
    };
  }, [at, count, blank, wake]);

  useEffect(() => {
    const e = engine.current;
    const stop = () => {
      cancelAnimationFrame(e.frame);
      e.frame = 0;
    };
    const fill = () => setNear(Math.ceil(innerWidth / stage.current!.offsetHeight / STEP)); // a screen's width either side
    const onResize = () => {
      fill();
      stop();
      wake();
    };
    fill();
    addEventListener("resize", onResize);
    return () => {
      removeEventListener("resize", onResize);
      stop();
    };
  }, [wake]);

  // Sideways wheel turns the shelf; up and down stays with the page. React's onWheel can't preventDefault.
  useEffect(() => {
    const el = stage.current?.parentElement;
    if (!el) return;
    let sum = 0;
    const onWheel = (ev: WheelEvent) => {
      if (Math.abs(ev.deltaX) <= Math.abs(ev.deltaY)) return;
      ev.preventDefault();
      sum += ev.deltaX;
      const turns = Math.trunc(sum / 90);
      if (!turns) return;
      sum -= turns * 90;
      onTurn(engine.current.target + turns);
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, [onTurn]);

  const tapeAt = (target: EventTarget) => {
    const tape = (target as Element).closest<HTMLElement>("[data-tape]");
    return tape ? Number(tape.dataset.tape) : -1;
  };

  const onDown = (ev: PointerEvent<HTMLDivElement>) => {
    if (ev.button !== 0) return;
    drag.current = { x: ev.clientX, from: engine.current.target, moved: false, lastX: ev.clientX, time: ev.timeStamp, speed: 0 };
  };
  const onMove = (ev: PointerEvent<HTMLDivElement>) => {
    const e = engine.current, d = drag.current, H = stage.current!.offsetHeight;
    if (d) {
      const dx = ev.clientX - d.x, ms = ev.timeStamp - d.time;
      if (ms > 0) {
        d.speed = 0.3 * d.speed + (0.7 * (d.lastX - ev.clientX)) / ms / (STEP * H);
        d.lastX = ev.clientX;
        d.time = ev.timeStamp;
      }
      if (!d.moved && Math.abs(dx) > 6) {
        d.moved = e.dragging = true;
        ev.currentTarget.setPointerCapture(ev.pointerId);
      }
      if (d.moved) e.target = d.from - dx / (STEP * H);
    } else if (ev.pointerType === "mouse") {
      const box = ev.currentTarget.getBoundingClientRect();
      const centre = stage.current!.getBoundingClientRect().left;
      e.mouseX = Math.max(-1, Math.min(1, (ev.clientX - centre) / (H * 0.5)));
      e.mouseY = ((ev.clientY - box.top) / box.height) * 2 - 1;
      e.hover = tapeAt(ev.target);
    }
    wake();
  };
  const onUp = (ev: PointerEvent<HTMLDivElement>) => {
    const e = engine.current, d = drag.current;
    drag.current = null;
    if (!d) return;
    e.dragging = false;
    if (d.moved) {
      e.target = land(e.target, d.from, ev.timeStamp - d.time < 60 ? d.speed : 0);
      if (ev.type === "pointerup") onTurn(e.target);
      return wake();
    }
    const index = ev.type === "pointerup" ? tapeAt(ev.target) : -1;
    if (index < 0) return;
    const turns = offset(index, e.target, count);
    if (turns === 0) onOpen();
    else onTurn(e.target + turns);
  };
  const onLeave = () => {
    Object.assign(engine.current, { hover: -1, mouseX: 0, mouseY: 0 });
    wake();
  };

  return (
    <div className="shelf" aria-hidden onPointerDown={onDown} onPointerMove={onMove} onPointerUp={onUp} onPointerCancel={onUp} onPointerLeave={onLeave} onDragStart={(e) => e.preventDefault()}>
      <div className={`stage ${ready ? "" : "still"}`} ref={stage}>
        {Array.from({ length: count }, (_, i) => (
          <Tape key={i} index={i} media={shows[i % shows.length]} away={Math.abs(offset(i, at, count))} near={near} start={offset(i, start, count)} blank={blank} />
        ))}
      </div>
    </div>
  );
}

/** `away`: how many tapes from the open one. `start`: the same when the shelf was first drawn, and which side. */
function Tape({ media, index, away, near, start, blank }: { media: Media; index: number; away: number; near: number; start: number; blank: boolean }) {
  const cover = coverOf(media);
  const small = cover && smaller(cover, "small");
  const open = away === 0;
  // The full cover can only be seen on a tape that is turned, so the ones next in line get theirs too. Once there, they stay.
  const asked = useRef({ small: "", full: "" });
  if (away <= near) asked.current.small = cover;
  if (open || (away === 1 && near > 3)) asked.current.full = cover;
  const name = spineTitle(titleOf(media.title));
  const native = media.title.native && media.title.native.length <= 14 && media.title.native !== name ? media.title.native : "";
  const oneLine = 1 / Math.max(name.length, 1);
  const twoLines = oneLine < 0.036;
  const size = twoLines ? Math.max(0.026, Math.min(0.048, 1 / (name.length / 2 + 4))) : Math.min(0.066, oneLine);
  const score = scoreOf(media);

  return (
    // Off a phone's screen until the engine says otherwise: each one drawn there slows the first picture.
    <div className={`tape ${blank ? "blank" : ""} tone-${index % 3} ${Math.abs(start) > 4 ? "max-sm:hidden" : ""} ${start === 0 ? "first" : ""}`} data-tape={index} style={{ "--tape": media.coverImage.color || "#c9b79a", ...(Math.abs(start) > SHOWN ? { display: "none" } : stand(start)) } as CSSProperties}>
      <div className="face side" />
      <div className="face spine">
        {small && asked.current.small === cover ? <img src={small} alt="" draggable={false} className="aspect-[1/1.15] w-full object-cover" /> : <span className="aspect-[1/1.15] w-full" />}
        <span className="flex min-h-0 max-w-full items-center gap-[calc(var(--H)*0.012)] overflow-hidden py-[calc(var(--H)*0.025)]">
          <span
            className={`spine-name max-h-full overflow-hidden ${twoLines ? "!whitespace-normal" : ""}`}
            style={{ fontSize: `calc(var(--H) * ${size.toFixed(4)})` }}
          >
            {name}
          </span>
          {native && !twoLines && <span className="spine-name text-[calc(var(--H)*0.024)]">{native}</span>}
        </span>
        {!blank && <span className="mb-[calc(var(--H)*0.025)] rounded-[2px] border-[1.5px] border-current px-[calc(var(--H)*0.012)] py-[calc(var(--H)*0.006)] font-title text-[calc(var(--H)*0.022)] leading-none">
          VHS
        </span>}
      </div>
      <Front id={media.id} open={open}>
        <div className="face front" style={small && asked.current.small === cover ? { backgroundImage: `url("${small}")`, backgroundSize: "cover" } : undefined}>
          {cover && asked.current.full === cover && <img src={cover} alt="" draggable={false} decoding="sync" fetchPriority={open ? "high" : undefined} className="h-full w-full object-cover" />}
          {score && (
            <span className="sticker">
              {score}
              <span className="mt-[0.3em] text-[0.42em]">of 10</span>
            </span>
          )}
        </div>
      </Front>
    </div>
  );
}

// The open tape is the one that carries its cover over to the show's page.
function Front({ id, open, children }: { id: number; open: boolean; children: React.ReactNode }) {
  const name = open && id > 0 ? `cover-${id}` : undefined;
  // Keyed by name: React only lets go of a name on unmount, and reports a duplicate when it comes round again.
  return (
    <ViewTransition key={name} name={name} share="tape-out" default="none">
      {children}
    </ViewTransition>
  );
}
