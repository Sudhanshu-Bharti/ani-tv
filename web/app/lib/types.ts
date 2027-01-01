export type Related = Pick<Media, "id" | "title" | "status" | "episodes" | "seasonYear" | "coverImage" | "nextAiringEpisode"> & { type: string; format: string; isAdult: boolean };

export interface Media {
  id: number;
  /** MyAnimeList's number for the show; 0 when it has none or the answer came from a list. */
  idMal: number;
  title: { romaji: string; english: string; native?: string };
  description: string;
  episodes: number;
  averageScore: number;
  genres: string[];
  status: string;
  season: string;
  seasonYear: number;
  coverImage: { large: string; extraLarge: string; color: string };
  bannerImage: string;
  nextAiringEpisode: { episode: number; airingAt: number } | null;
  streamingEpisodes: { title: string; thumbnail: string }[];
  relations: {
    edges: {
      relationType: string;
      node: Related;
    }[];
  };
  recommendations: { nodes: { rating: number; mediaRecommendation: Related | null }[] | null };
}

export interface ScraperEpisode {
  number: number;
  title: string;
  image: string;
}

export interface ShowInfo {
  id: number;
  title: string;
  total: number;
  cover: string;
  color: string;
}

export interface LibraryShow extends ShowInfo {
  watched: number[];
  lastEp: number;
  updatedAt: number;
  dub: boolean;
  resumeEp: number;
  resumeAt: number;
  resumeDur: number;
  /** Taken out of Continue watching; playing it again brings it back. */
  hidden?: boolean;
}

export interface Library {
  shows: Record<number, LibraryShow>;
  watchLater: number[];
  completed: number[];
  history: { showId: number; title: string; ep: number; at: number }[];
  settings: { dub: boolean; quality: string; autoplay: boolean };
}
