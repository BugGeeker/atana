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

export interface ActorCredit {
  media_type: 'movie' | 'series'
  media_id: number
  title: string
  cover: string
  release_date: string
  job: string
  character: string
}

export interface Actor {
  id: number
  avatar: string
  name_cn: string
  name_original: string
  overview: string
  movie_count: number
  characters: string[]
  favorite: boolean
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

export interface Collection {
  id: number
  name: string
  overview: string
  source: string
  source_id: string
  poster: string
  backdrop: string
  movie_count: number
  created_at?: string
  updated_at?: string
}

export interface CollectionDetail {
  collection: Collection
  movies: Movie[]
}

export interface EmbeddedSubtitle {
  index: number
  title: string
  language: string
}

export interface AudioStream {
  index: number
  title: string
  language: string
  codec: string
  is_default: boolean
}

export interface PlaybackInfo {
  playback_type: string
  container: string
  file_size: number
  width: number
  height: number
  video_codec: string
  video_range: string
  video_bitrate: number
  frame_rate: string
  bit_depth: number
  pixel_format: string
  audio_codec: string
  audio_channels: number
  audio_bitrate: number
  sample_rate: number
}

export interface PlaybackProgress {
  id: number
  user_id: number
  movie_id: number
  position: number
  duration: number
  status: 'playing' | 'paused' | 'completed'
  subtitle_track: string
  audio_stream_index: number | null
  created_at: string
  updated_at: string
}

export interface Movie {
  id: number
  library_id: number
  library_name: string
  collection_id: number
  collection_name: string
  title: string
  original_title: string
  code: string
  media_type: 'movie' | 'tv'
  series_id: number
  season_number: number
  episode_number: number
  episode_title: string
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
  resolution: string
  video_range: string
  audio_spec: string
  watched: boolean
  favorite: boolean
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
  media_type: 'movie' | 'tv'
  movie_count: number
  series_count?: number
  created_at?: string
}

export interface Series {
  id: number
  library_id: number
  library_name: string
  title: string
  original_title: string
  cover: string
  backdrop: string
  logo: string
  overview: string
  rating: number
  first_air_date: string
  country: string
  certification: string
  scrape_source: string
  scrape_source_id: string
  scrape_source_url: string
  episode_count: number
  season_count: number
  scraped: boolean
  watched: boolean
  favorite: boolean
  actors: ActorLink[]
  categories: Category[]
  created_at?: string
  updated_at?: string
}

export interface SeriesInput {
  title: string
  original_title: string
  cover: string
  backdrop: string
  logo: string
  overview: string
  rating: number
  first_air_date: string
  country: string
  certification: string
  category_ids: number[]
  actors: MovieActorInput[]
}

export interface SeriesSeason {
  season_number: number
  title: string
  overview: string
  poster: string
  air_date: string
  episode_count: number
  episodes: Movie[]
}

export interface SeriesDetail {
  series: Series
  seasons: SeriesSeason[]
}

export interface ScanStatus {
  status: 'idle' | 'queued' | 'running' | 'done' | 'failed'
  message: string
  imported: number
  updated: number
  skipped: number
  removed?: number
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

export interface StorageEntry {
  name: string
  path: string
  is_dir: boolean
  size: number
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

export interface MediaStatsSummary {
  all: number
  favorites: number
  movies: number
  tv: number
  other: number
  libraries: Array<{ id: number; name: string; count: number }>
}

export interface Stats {
  movies: number
  episodes: number
  series: number
  actors: number
  categories: number
  libraries: number
  storages: number
  unscraped: number
  subtitles: number
  collections: number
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

export interface BackgroundTask {
  id: string
  type: string
  title: string
  status: 'queued' | 'running' | 'done' | 'failed'
  message: string
  started_at: string
  finished_at?: string
  group_key?: string
  group_title?: string
  subtitle?: string
}

export interface TaskList {
  items: BackgroundTask[]
  total: number
  active: number
  failed: number
}

export interface MovieFilters {
  query: string
  category_id: number
  resolution: string
  video_range: string
  audio_spec: string
  country: string
  year: string
  watched: string
  favorite: string
}

export interface MovieFacets {
  countries: string[]
  years: string[]
}

export type FavoriteType = 'movie' | 'series' | 'episode' | 'actor'

export interface FavoriteItem {
  type: FavoriteType
  id: number
  title: string
  subtitle: string
  cover: string
  favorited_at?: string
  series_id?: number
  season_number?: number
  episode_number?: number
  episode_title?: string
  season_count?: number
  episode_count?: number
  name_cn?: string
  name_original?: string
  movie_count?: number
}

export interface FavoriteList {
  items: FavoriteItem[]
  total: number
  counts: Record<FavoriteType | 'all', number>
}
