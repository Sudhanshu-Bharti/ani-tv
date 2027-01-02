"use client";

import { useEffect, useState } from "react";
import { Tabs } from "radix-ui";
import { coverOf, getJSON, peek, smaller, titleOf } from "../lib/media";
import { weekOf, type Scheduled, type Slot } from "../lib/schedule";
import { useLibrary } from "../lib/use-library";
import { useRoom } from "../lib/use-room";
import { ShowLink } from "../components/show-link";
import { TabTitle } from "../components/tab-title";
import { PenCircle } from "../components/opensourceui/pen-circle";

const URL = "/api/schedule";
const nameOf = (day: Date, i: number) => (i === 0 ? "Today" : i === 1 ? "Tomorrow" : day.toLocaleDateString(undefined, { weekday: "long" }));

export default function SchedulePage() {
  const [all, setAll] = useState(() => peek<Scheduled[]>(URL));
  const [failed, setFailed] = useState(false);
  const [onlyMine, setOnlyMine] = useState(false);
  const { library } = useLibrary();
  useRoom();

  const load = () => {
    setFailed(false);
    getJSON<Scheduled[]>(URL).then(setAll).catch(() => setFailed(true));
  };
  useEffect(load, []);

  const isMine = (s: Slot) => !!library.shows[s.media.id] && !library.shows[s.media.id].hidden;
  const week = weekOf(all ?? []);
  const anyMine = week.some((d) => d.slots.some(isMine));
  const days = week.map((d) => ({ ...d, slots: onlyMine && anyMine ? d.slots.filter(isMine) : d.slots }));

  return (
    <div className="wrap pt-6 max-sm:pt-0">
      <TabTitle name="Schedule" />
      <h1 className="max-sm:sr-only text-[clamp(48px,9vw,132px)]">This week</h1>
      {!all ? (
        failed ? (
          <div className="py-10">
            <p className="text-[20px]">The schedule didn&rsquo;t load.</p>
            <button onClick={load} className="btn mt-6">Try again</button>
          </div>
        ) : (
          <div className="mt-10 grid gap-4 max-sm:mt-4" role="status" aria-label="Loading">
            {Array.from({ length: 6 }, (_, i) => <div key={i} className="h-[98px] rounded-[3px] bg-wash" />)}
          </div>
        )
      ) : (
        <Tabs.Root defaultValue="0" onValueChange={() => scrollTo(0, 0)}>
          <div className="strip mt-10 mb-8 flex flex-wrap items-start justify-between gap-x-8 gap-y-4">
            <Tabs.List aria-label="Day" className="flex flex-wrap gap-1.5 sm:gap-2">
              {days.map(({ day, slots }, i) => (
                <Tabs.Trigger key={i} value={`${i}`} className="tag gap-2 max-sm:px-2.5">
                  {nameOf(day, i)}
                  {slots.length > 0 && <span className="font-medium tabular-nums max-sm:sr-only">{slots.length}</span>}
                </Tabs.Trigger>
              ))}
            </Tabs.List>
            {anyMine && (
              <button onClick={() => setOnlyMine(!onlyMine)} aria-pressed={onlyMine} className="tag gap-2.5">
                Only my shows <span className="font-medium">{onlyMine ? "on" : "off"}</span>
              </button>
            )}
          </div>
          {days.map(({ slots }, i) => (
            <Tabs.Content key={i} value={`${i}`} className="rounded-[3px]">
              {slots.length ? (
                <ul className="grid gap-x-8 sm:grid-cols-2 lg:grid-cols-3">
                  {slots.map((s) => <Row key={`${s.media.id} ${s.airingAt}`} slot={s} mine={isMine(s)} />)}
                </ul>
              ) : (
                <p className="py-6 text-[20px]">{onlyMine ? "None of your shows air this day." : "Nothing airs this day."}</p>
              )}
            </Tabs.Content>
          ))}
        </Tabs.Root>
      )}
    </div>
  );
}

function Row({ slot, mine }: { slot: Slot; mine: boolean }) {
  const { media, episode, through, airingAt } = slot;
  const at = new Date(airingAt * 1000);
  const what = through > episode ? `Episodes ${episode} to ${through}` : `Episode ${episode}`;
  return (
    <li className="border-t-2 border-line">
      <ShowLink id={media.id} className="flex h-full items-center gap-4 py-4 hover:bg-wash">
        <img src={smaller(coverOf(media), "medium")} alt="" loading="lazy" className="h-[98px] w-[70px] shrink-0 rounded-[3px] bg-wash object-cover" />
        <span className="min-w-0">
          <time dateTime={at.toISOString()} className="block text-[16px] font-bold tabular-nums">
            {at.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" })}
            {+at <= Date.now() && <span className="ml-2 font-medium text-soft">Aired</span>}
          </time>
          <span className="mt-0.5 line-clamp-2 text-[18px] leading-snug font-bold">{titleOf(media.title)}</span>
          <span className="mt-1.5 block text-[16px]">
            {mine ? (
              <span className="ml-1.5 inline-block py-1 font-bold"><PenCircle>{what}</PenCircle><span className="sr-only">, on your list</span></span>
            ) : (
              <span className="text-soft">{what}</span>
            )}
          </span>
        </span>
      </ShowLink>
    </li>
  );
}
