"use client";

import { useState, type ReactNode } from "react";
import Link, { useLinkStatus } from "next/link";

/** Loads the show's page ahead once you reach for it, not for every show on screen: a page nobody has opened today asks AniList. */
export function ShowLink({ id, className, children }: { id: number; className?: string; children: ReactNode }) {
  const [near, setNear] = useState(false);
  const reach = () => setNear(true);
  return (
    <Link href={`/show/${id}`} prefetch={near ? null : false} onPointerEnter={reach} onFocus={reach} className={className}>
      {children}
      <Opening />
    </Link>
  );
}

/** Shows the tap landed while the show's page is on its way. */
function Opening() {
  return useLinkStatus().pending && <span className="opening" aria-hidden />;
}
