"use client";

// From OpenSourceUI (https://opensourceui.in), (c) 2026 Bidyut Kundu, adapted.
// Personal and non-commercial use only, with visible credit: not covered by this repo's MIT license.

const TRACK =
  "relative flex h-[1.5em] w-[3em] items-center rounded-md bg-[#e8e8e8] shadow-[inset_0_0_0.0625em_0.125em_rgba(255,255,255,0.2),inset_0_0_0.0625em_0.125em_rgba(0,0,0,0.4)] transition-[background-color] duration-200 motion-reduce:transition-none peer-checked:bg-[#f3b519] peer-checked:[&>span]:left-[1.5625em]";

const KNOB =
  "absolute left-[0.0625em] flex h-[1.375em] w-[1.375em] items-center justify-center rounded-[0.3125em] bg-[#e8e8e8] shadow-[inset_0_-0.0625em_0.0625em_0.125em_rgba(0,0,0,0.1),inset_0_-0.125em_0.0625em_rgba(0,0,0,0.2),inset_0_0.1875em_0.0625em_rgba(255,255,255,0.3),0_0.125em_0.125em_rgba(0,0,0,0.5)] transition-[left] duration-200 motion-reduce:transition-none";

export function DimpleSwitch({ checked, onCheckedChange, label }: { checked: boolean; onCheckedChange: (checked: boolean) => void; label: string }) {
  return (
    <label className="relative inline-flex cursor-pointer items-center justify-center rounded-lg bg-linear-to-b from-[#d5d5d5] to-[#e8e8e8] p-0.5 text-2xl shadow-[0_1px_1px_rgba(255,255,255,0.6)] has-[:focus-visible]:outline-3 has-[:focus-visible]:outline-offset-3 has-[:focus-visible]:outline-ink">
      <input
        type="checkbox"
        role="switch"
        checked={checked}
        aria-label={label}
        onChange={(e) => onCheckedChange(e.target.checked)}
        className="peer absolute -inset-y-1 inset-x-0 z-10 cursor-pointer appearance-none opacity-0"
      />
      <span aria-hidden className={TRACK}>
        <span className={KNOB}>
          <span className="absolute grid grid-cols-3 gap-0.5">
            {Array.from({ length: 12 }, (_, i) => (
              <span key={i} className="size-0.5 rounded-full bg-[radial-gradient(circle_at_50%_0,#f5f5f5,#c4c4c4)]" />
            ))}
          </span>
        </span>
      </span>
    </label>
  );
}
