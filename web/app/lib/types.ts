export interface Media {
  id: number;
  title: { romaji: string; english: string };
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
      node: {
        id: number;
        type: string;
        format: string;
        title: { romaji: string; english: string };
      };
    }[];
  };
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
}

export interface Library {
  shows: Record<number, LibraryShow>;
  watchLater: number[];
  completed: number[];
  history: { showId: number; title: string; ep: number; at: number }[];
  settings: { dub: boolean; quality: string };
}
