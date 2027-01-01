// What the 18+ section shows, kept apart from the route so it can be tested.
export interface Title {
  slug: string;
  name: string;
  search_titles: string;
  description: string;
  cover_url: string;
  tags: string[];
}

export interface Row {
  title: string;
  items: Title[];
}

const BARRED_TAGS = new Set(["school girl", "2000-year-old dragon girl"]);
const BARRED_WORDS =
  /\b(loli\w*|shota\w*|shou?nen|shoujo|imouto|gakuen|jogakuen|school\w*|students?|under-?age\w*|minors?|teen\w*|child|children|kids?|(little|young|younger) (girl|boy|sister|brother)s?)\b/i;

/** Nothing that involves, or might involve, minors. Strict on purpose: it drops some titles that would be fine. */
export const allowed = (t: Title) =>
  !(t.tags ?? []).some((tag) => BARRED_TAGS.has(tag.toLowerCase())) && !BARRED_WORDS.test(`${t.name} ${t.search_titles} ${t.description}`);

const ROWS: Record<string, string> = { Trending: "Trending", "New Releases": "New releases", "Recent Uploads": "Recently added" };

/** The homepage's own sections, in the order of ROWS. */
export function rowsOf(html: string, titles: Map<string, Title>): Row[] {
  const found = new Map<string, Title[]>();
  for (const part of html.split(/<h2[^>]*>/).slice(1)) {
    const slugs = new Set([...part.matchAll(/href="\/videos\/hentai\/([^"]+)"/g)].map((m) => m[1]));
    found.set(part.slice(0, part.indexOf("<")).trim(), [...slugs].flatMap((s) => titles.get(s) ?? []));
  }
  return Object.entries(ROWS)
    .map(([heading, title]) => ({ title, items: found.get(heading) ?? [] }))
    .filter((r) => r.items.length);
}

/** The episode `by` places along in the same series: "some-show-1" is followed by "some-show-2". */
export function sibling(slug: string, by: number, titles: Map<string, Title>): Title | undefined {
  const m = slug.match(/^(.+)-(\d+)$/);
  return m ? titles.get(`${m[1]}-${+m[2] + by}`) : undefined;
}

export const matches = (t: Title, q: string) => `${t.name} ${t.search_titles} ${(t.tags ?? []).join(" ")}`.toLowerCase().includes(q.toLowerCase());
