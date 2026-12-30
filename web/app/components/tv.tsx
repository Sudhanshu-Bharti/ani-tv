export function Antennas() {
  return (
    <svg viewBox="0 0 200 60" className="mx-auto -mb-[2px] block h-12 w-40 sm:h-14 sm:w-[187px]" fill="none" stroke="var(--ink)" strokeWidth="3" strokeLinecap="round" aria-hidden>
      <path d="M94 58 48 8M106 58l42-44" />
      <circle cx="48" cy="8" r="5" fill="var(--ink)" stroke="none" />
      <circle cx="148" cy="14" r="5" fill="var(--ink)" stroke="none" />
      <path d="M80 58.5h40" />
    </svg>
  );
}

export function DubKnob({ dub, onChange }: { dub: boolean; onChange: (dub: boolean) => void }) {
  return (
    <div className="grid justify-items-center gap-2">
      <button
        role="switch"
        aria-checked={dub}
        aria-label="English dub"
        onClick={() => onChange(!dub)}
        className="knob"
        style={{ "--turn": dub ? "45deg" : "-45deg" } as React.CSSProperties}
      />
      <p className="flex gap-3 text-[14px]" aria-hidden>
        <span className={dub ? "text-soft" : "font-bold"}>Sub</span>
        <span className={dub ? "font-bold" : "text-soft"}>Dub</span>
      </p>
    </div>
  );
}
