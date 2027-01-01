export interface Season {
  season: string;
  year: number;
  label: string;
}

export function recentSeasons(count = 8): Season[] {
  const names = ["Winter", "Spring", "Summer", "Fall"];
  const now = new Date();
  let idx = Math.floor(now.getMonth() / 3);
  let year = now.getFullYear();
  return Array.from({ length: count }, () => {
    const s = { season: names[idx].toUpperCase(), year, label: `${names[idx]} ${year}` };
    if (--idx < 0) {
      idx = 3;
      year--;
    }
    return s;
  });
}
