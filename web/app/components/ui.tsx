"use client";

import { Progress, Select, ToggleGroup } from "radix-ui";
import { Icon } from "./typicon";
import { useLibrary } from "../lib/use-library";

export interface Option {
  value: string;
  label: string;
}

// Inside the player these keys move the choice, so the player must leave them alone.
const KEYS = { keysused: "Space Enter ArrowLeft ArrowRight" };

/** One pick from a few. With `clearable`, pressing the pick again lets go of it. */
export function Choice({
  label,
  options,
  value,
  onChange,
  clearable,
  className = "flex-wrap",
}: {
  label: string;
  options: Option[];
  value: string;
  onChange: (value: string) => void;
  clearable?: boolean;
  className?: string;
}) {
  return (
    <ToggleGroup.Root
      type="single"
      aria-label={label}
      value={value}
      onValueChange={(v) => (v || clearable) && onChange(v)}
      className={`flex gap-2 ${className}`}
    >
      {options.map((o) => (
        <ToggleGroup.Item key={o.value} value={o.value} className="tag" {...KEYS}>
          {o.label}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  );
}

export function AudioChoice() {
  const { library, setDub } = useLibrary();
  return (
    <Choice
      label="Audio"
      options={[{ value: "sub", label: "Sub" }, { value: "dub", label: "Dub" }]}
      value={library.settings.dub ? "dub" : "sub"}
      onChange={(v) => setDub(v === "dub")}
    />
  );
}

const ANY = "any"; // Radix reserves the empty string for "nothing picked"

interface PickerProps {
  label: string;
  /** Adds a choice for "no pick". */
  any?: string;
  options: Option[];
  value: string;
  onChange: (value: string) => void;
  /** Where the list opens, for fullscreen: only what is inside the fullscreen element shows there. */
  container?: HTMLElement | null;
}

export function Picker({ label, any, options, value, onChange, container }: PickerProps) {
  return (
    <Select.Root value={value || ANY} onValueChange={(v) => onChange(v === ANY ? "" : v)}>
      <Select.Trigger aria-label={label} className="tag gap-3" {...KEYS}>
        <Select.Value />
        <Select.Icon>
          <Icon name="down" className="-mr-1.5 h-5 w-5" />
        </Select.Icon>
      </Select.Trigger>
      <Select.Portal container={container}>
        <Select.Content position="popper" sideOffset={6} align="end" className="picks z-50 max-h-[min(20rem,var(--radix-select-content-available-height))] min-w-44 overflow-hidden rounded-md bg-ink p-1.5 text-room">
          <Select.Viewport>
            {[...(any ? [{ value: ANY, label: any }] : []), ...options].map((o) => (
              <Select.Item
                key={o.value}
                value={o.value}
                {...KEYS}
                className="flex h-11 cursor-pointer items-center rounded px-3 text-[16px] font-bold outline-none data-[highlighted]:bg-room data-[highlighted]:text-ink"
              >
                <Select.ItemText>{o.label}</Select.ItemText>
              </Select.Item>
            ))}
          </Select.Viewport>
        </Select.Content>
      </Select.Portal>
    </Select.Root>
  );
}

export function Meter({ value, className = "" }: { value: number; className?: string }) {
  return (
    <Progress.Root value={Math.round(value * 100)} aria-label="Watched" className={`block h-1.5 overflow-hidden rounded-full bg-black/45 ${className}`}>
      <Progress.Indicator className="block h-full bg-pen" style={{ width: `${value * 100}%` }} />
    </Progress.Root>
  );
}
