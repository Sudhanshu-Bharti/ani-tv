"use client";

import type { ReactNode } from "react";
import { useLinkStatus } from "next/link";
import { ReachLink } from "./reach-link";

export function ShowLink({ id, className, children }: { id: number; className?: string; children: ReactNode }) {
  return (
    <ReachLink href={`/show/${id}`} className={className}>
      {children}
      <Opening />
    </ReachLink>
  );
}

/** Shows the tap landed while the show's page is on its way. */
function Opening() {
  return useLinkStatus().pending && <span className="opening" aria-hidden />;
}
