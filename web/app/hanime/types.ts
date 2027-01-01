export interface HanimeItem {
  slug: string;
  name: string;
  cover_url: string;
}

export interface HanimeRow {
  title: string;
  items: HanimeItem[];
}
