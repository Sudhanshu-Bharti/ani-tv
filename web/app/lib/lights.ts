// Self-contained: the layout inlines its source so the lights are right before first paint.
export function lightsOn(): boolean {
  try {
    const picked = localStorage.getItem("ani-tv-lights");
    if (picked) return picked === "on";
  } catch {} // storage blocked: go by the hour
  const hour = new Date().getHours();
  return hour >= 7 && hour < 20;
}
