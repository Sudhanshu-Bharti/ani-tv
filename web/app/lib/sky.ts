export type Sky = "deep" | "dawn" | "morning" | "day" | "evening" | "late";

// Self-contained: the layout inlines its source so the sky is right before first paint.
export function skyAt(hour: number): Sky {
  if (hour < 5) return "deep";
  if (hour < 7) return "dawn";
  if (hour < 11) return "morning";
  if (hour < 17) return "day";
  if (hour < 20) return "evening";
  return "late";
}
