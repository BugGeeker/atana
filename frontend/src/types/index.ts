export interface User {
  id: number
  username: string
  display_name: string
  role: 'admin' | 'user'
  created_at?: string
  library_ids: number[]
}

export interface ActorLink {
  actor_id: number
  name_cn: string
  name_original: string
  avatar: string
  character: string
  job: string
}

export interface Actor {
  id: number
  avatar: string
  name_cn: string
  name_original: string
  movie_count: number
  characters: string[]
}

export interface Category {
  id: number
  raw_name: string
  display_name: string
  visible: boolean
  movie_count?: number
}

export interface Subtitle {
  id: number
  movie_id: number
  title: string
  language: string
  format: string
  source: string
  created_at: string
}

export interface ScrapeCandidate {
  id: string
  title: string
  original_title?: string
  year?: string
  overview?: string
  cover?: string
  rating?: number
  source_url?: string
}

export interface Movie {
  id: number
  library_id: number
  library_name: string
  title: string
  original_title: string
  code: string
  cover: string
  backdrop: string
  logo: string
  overview: string
  rating: number
  release_date: string
  country: string
  certification: string
  scrape_source: string
  scrape_source_id: string
  scrape_source_url: string
  file_path: string
  file_size: number
  duration: number
  width: number
  height: number
  created_at: string
  updated_at: string
  actors: ActorLink[]
  categories: Category[]
  subtitles?: Subtitle[]
  has_file: boolean
}

export interface MovieActorInput {
  actor_id?: number
  name_cn: string
  name_original: string
  avatar?: string
  character: string
  job: string
}

export interface MovieInput {
  library_id: number
  title: string
  original_title: string
  code: string
  cover: string
  backdrop: string
  logo: string
  overview: string
  rating: number
  release_date: string
  country: string
  certification: string
  scrape_source?: string
  scrape_source_id?: string
  scrape_source_url?: string
  file_path: string
  category_ids: number[]
  actors: MovieActorInput[]
}

export interface Library {
  id: number
  name: string
  description: string
  storage_id: number
  storage_name: string
  storage_type: string
  root_path: string
  scrape_source_id: number
  movie_count: number
  created_at?: string
}

export interface ScanStatus {
  status: 'idle' | 'queued' | 'running' | 'done' | 'failed'
  message: string
  imported: number
  updated: number
  skipped: number
  total: number
  started_at?: string
  finished_at?: string
}

export interface StorageItem {
  id: number
  name: string
  type: string
  config: Record<string, string>
  enabled: boolean
  created_at?: string
}

export interface ScrapeSource {
  id: number
  name: string
  type: string
  base_url: string
  api_key: string
  config: Record<string, string>
  enabled: boolean
  priority: number
  created_at?: string
}

export interface SubtitleSource {
  id: number
  name: string
  type: string
  config: Record<string, string>
  enabled: boolean
  created_at?: string
}

export interface TranslateProvider {
  id: number
  name: string
  type: string
  config: Record<string, string>
  enabled: boolean
  created_at?: string
}

export interface PageResult<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface Stats {
  movies: number
  actors: number
  categories: number
  libraries: number
  storages: number
  unscraped: number
  subtitles: number
  recent: Movie[]
}

export interface SubtitleCandidate {
  source_id: number
  source: string
  source_type: string
  title: string
  language: string
  format: string
  url: string
  score: number
  direct: boolean
}

export interface Health {
  status: string
  db: string
  cache: string
  queue: string
}

export interface MovieFilters {
  query: string
  library_id: number
  category_id: number
  actor_id: number
  country: string
  scraped: string
  sort: string
  order: 'asc' | 'desc'
}
