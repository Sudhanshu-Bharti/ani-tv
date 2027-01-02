"use client";

import { useState, type ComponentProps } from "react";
import Link from "next/link";

/** Loads its page ahead once you reach for it, not for being on screen: a show nobody has opened today asks AniList, and an episode brings the whole player. */
export function ReachLink({ onReach, ...props }: Omit<ComponentProps<typeof Link>, "prefetch" | "onPointerEnter" | "onFocus"> & { onReach?: () => void }) {
  const [near, setNear] = useState(false);
  const reach = () => {
    setNear(true);
    onReach?.();
  };
  return <Link prefetch={near ? null : false} onPointerEnter={reach} onFocus={reach} {...props} />;
}
