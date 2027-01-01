// The "circle" style of AnnotatedText from OpenSourceUI (https://opensourceui.in), (c) 2026 Bidyut Kundu, adapted.
// Personal and non-commercial use only, with visible credit: not covered by this repo's MIT license.

export function PenCircle({ children }: { children: React.ReactNode }) {
  return (
    <span className="relative inline-block px-2 whitespace-nowrap">
      {children}
      <svg
        className="pointer-events-none absolute inset-[-0.6em_-0.55em] h-[calc(100%+1.2em)] w-[calc(100%+1.1em)] text-pen"
        viewBox="0 0 220 64"
        fill="none"
        stroke="currentColor"
        strokeLinecap="round"
        preserveAspectRatio="none"
        aria-hidden
      >
        <filter id="pen-rough" x="-30%" y="-30%" width="160%" height="160%">
          <feTurbulence type="fractalNoise" baseFrequency={0.045} numOctaves={2} seed={4} result="n" />
          <feDisplacementMap in="SourceGraphic" in2="n" scale={2.6} xChannelSelector="R" yChannelSelector="G" />
        </filter>
        <path
          d="M40,40 C20,23 53,7 102,5 C153,3 207,11 211,29 C215,47 167,60 109,60 C59,60 15,53 19,35 C21,27 27,22 37,20"
          strokeWidth={3}
          filter="url(#pen-rough)"
        />
        <path
          d="M43,37 C28,25 58,9 105,7 C151,6 199,14 206,29 C212,45 167,57 110,58"
          strokeWidth={1.5}
          opacity={0.55}
          filter="url(#pen-rough)"
        />
      </svg>
    </span>
  );
}
