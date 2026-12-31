import { http } from './http'
import type {
  Actor,
  ActorCredit,
  AudioStream,
  Category,
  Collection,
  CollectionDetail,
  EmbeddedSubtitle,
  FavoriteList,
  Health,
  Library,
  MediaStatsSummary,
  Movie,
  MovieFacets,
  PlaybackProgress,
  MovieInput,
  PageResult,
  PlaybackInfo,
  ScanStatus,
  ScrapeCandidate,
  ScrapeSource,
  Series,
  SeriesDetail,
  SeriesInput,
  Stats,
  StorageEntry,
  StorageItem,
  Subtitle,
  SubtitleCandidate,
  SubtitleSource,
  TaskList,
  TranslateProvider,
  User,
} from '../types'

export const authApi = {
  async setupStatus() {
    const { data } = await http.get<{ initialized: boolean }>('/api/auth/setup-status')
    return data
  },
  async setup(payload: { username: string; password: string; display_name?: string }) {
    const { data } = await http.post<{ token: string; user: User }>('/api/auth/setup', payload)
    return data
  },
  async login(payload: { username: string; password: string }) {
    const { data } = await http.post<{ token: string; user: User }>('/api/auth/login', payload)
    return data
  },
  async register(payload: { username: string; password: string; display_name?: string }) {
    const { data } = await http.post<{ token: string; user: User }>('/api/auth/register', payload)
    return data
  },
  async me() {
    const { data } = await http.get<User>('/api/auth/me')
    return data
  },
  async changePassword(payload: { old_password: string; new_password: string }) {
    const { data } = await http.post<{ changed: boolean }>('/api/auth/change-password', payload)
    return data
  },
}

export const systemApi = {
  async health() {
    const { data } = await http.get<Health>('/api/health')
    return data
  },
  async stats() {
    const { data } = await http.get<Stats>('/api/stats')
    return data
  },
  async statsSummary() {
    const { data } = await http.get<MediaStatsSummary>('/api/stats/summary')
    return data
  },
  async tasks() {
    const { data } = await http.get<TaskList>('/api/tasks')
    return data
  },
  async clearTasks() {
    const { data } = await http.post<{ removed: number }>('/api/tasks/clear')
    return data
  },
}

export const favoritesApi = {
  async list(params: { sort?: string; order?: 'asc' | 'desc'; type?: string } = {}) {
    const { data } = await http.get<FavoriteList>('/api/favorites', { params })
    return data
  },
}

export const moviesApi = {
  async list(params: Record<string, string | number>) {
    const { data } = await http.get<PageResult<Movie>>('/api/movies', { params })
    return data
  },
  async get(id: number) {
    const { data } = await http.get<Movie>(`/api/movies/${id}`)
    return data
  },
  async facets() {
    const { data } = await http.get<MovieFacets>('/api/movies/facets')
    return data
  },
  async setWatched(id: number, watched: boolean) {
    const { data } = await http.post<Movie>(`/api/movies/${id}/watched`, { watched })
    return data
  },
  async setFavorite(id: number, favorite: boolean) {
    const { data } = await http.post<Movie>(`/api/movies/${id}/favorite`, { favorite })
    return data
  },
  async getProgress(id: number) {
    const { data } = await http.get<PlaybackProgress | null>(`/api/movies/${id}/progress`)
    return data
  },
  async embeddedSubtitles(id: number) {
    const { data } = await http.get<{ items: EmbeddedSubtitle[] }>(
      `/api/movies/${id}/embedded-subtitles`,
    )
    return data.items
  },
  async audioTracks(id: number) {
    const { data } = await http.get<{ items: AudioStream[] }>(`/api/movies/${id}/audio-tracks`)
    return data.items
  },
  async playbackInfo(id: number, mode: 'direct' | 'transcode') {
    const { data } = await http.get<{ item: PlaybackInfo }>(`/api/movies/${id}/playback-info`, {
      params: { mode },
    })
    return data.item
  },
  async strmTarget(id: number) {
    const { data } = await http.get<{ url: string }>(`/api/movies/${id}/strm-target`)
    return data.url
  },
  embeddedSubtitleUrl(id: number, index: number, token: string) {
    return `/api/movies/${id}/embedded-subtitles/${index}?token=${encodeURIComponent(token)}`
  },
  async saveProgress(
    id: number,
    payload: {
      position: number
      duration: number
      status: 'playing' | 'paused' | 'completed'
      subtitle_track: string
      audio_stream_index: number | null
    },
  ) {
    const { data } = await http.post<PlaybackProgress>(`/api/movies/${id}/progress`, payload)
    return data
  },
  async update(id: number, input: MovieInput) {
    const { data } = await http.put<Movie>(`/api/movies/${id}`, input)
    return data
  },
  async remove(id: number, deleteFile = false) {
    const { data } = await http.delete<{ deleted: boolean; file_deleted: boolean }>(
      `/api/movies/${id}`,
      { params: deleteFile ? { delete_file: 'true' } : undefined },
    )
    return data
  },
  async scrapeSearch(id: number, payload: { source_id?: number; query?: string }) {
    const { data } = await http.post<{
      items: ScrapeCandidate[]
      provider: string
      source_id: number
    }>(`/api/movies/${id}/scrape/search`, payload, { timeout: 60_000 })
    return data
  },
  async scrape(id: number, payload: { source_id?: number; query?: string; candidate_id?: string }) {
    const { data } = await http.post<{ movie: Movie; provider: string }>(
      `/api/movies/${id}/scrape`,
      payload,
      { timeout: 60_000 },
    )
    return data
  },
  async translate(id: number, payload: { provider_id?: number; target_lang?: string }) {
    const { data } = await http.post<{
      movie: Movie
      provider: string
      translated: Record<string, string>
      categories_updated: number
    }>(`/api/movies/${id}/translate`, payload)
    return data
  },
  async subtitles(id: number) {
    const { data } = await http.get<{ items: Subtitle[] }>(`/api/movies/${id}/subtitles`)
    return data
  },
  async searchSubtitles(id: number, payload: { query?: string; language?: string }) {
    const { data } = await http.post<{
      items: SubtitleCandidate[]
      errors: { source: string; error: string }[]
      query: string
    }>(`/api/movies/${id}/subtitles/search`, payload)
    return data
  },
  async downloadSubtitle(
    id: number,
    payload: {
      source_id: number
      title: string
      language: string
      format: string
      url: string
      direct: boolean
    },
  ) {
    const { data } = await http.post<Subtitle>(`/api/movies/${id}/subtitles/download`, payload)
    return data
  },
  async deleteSubtitle(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/subtitles/${id}`)
    return data
  },
}

export const seriesApi = {
  async list(params: Record<string, string | number>) {
    const { data } = await http.get<PageResult<Series>>('/api/series', { params })
    return data
  },
  async get(id: number) {
    const { data } = await http.get<SeriesDetail>(`/api/series/${id}`)
    return data
  },
  async setWatched(id: number, watched: boolean) {
    const { data } = await http.post<Series>(`/api/series/${id}/watched`, { watched })
    return data
  },
  async setFavorite(id: number, favorite: boolean) {
    const { data } = await http.post<Series>(`/api/series/${id}/favorite`, { favorite })
    return data
  },
  async update(id: number, payload: SeriesInput) {
    const { data } = await http.put<Series>(`/api/series/${id}`, payload)
    return data
  },
  async scrape(
    id: number,
    payload: { source_id?: number; query?: string; candidate_id?: string } = {},
  ) {
    const { data } = await http.post<{ series: Series; provider: string; requeued: number }>(
      `/api/series/${id}/scrape`,
      payload,
      { timeout: 60_000 },
    )
    return data
  },
  async remove(id: number, deleteFile = false) {
    const { data } = await http.delete<{
      deleted: boolean
      episodes: number
      files_deleted: number
    }>(`/api/series/${id}`, { params: deleteFile ? { delete_file: 'true' } : undefined })
    return data
  },
}

export const collectionsApi = {
  async list(query = '') {
    const { data } = await http.get<{ items: Collection[]; total: number }>('/api/collections', {
      params: query ? { query } : undefined,
    })
    return data
  },
  async get(id: number) {
    const { data } = await http.get<CollectionDetail>(`/api/collections/${id}`)
    return data
  },
  async sync() {
    const { data } = await http.post<{
      checked: number
      updated: number
      failed: number
      message: string
    }>('/api/collections/sync')
    return data
  },
}

export const actorsApi = {
  async get(id: number) {
    const { data } = await http.get<{ actor: Actor; credits: ActorCredit[] }>(`/api/actors/${id}`)
    return data
  },
  async list(query = '', favorite = false) {
    const { data } = await http.get<{ items: Actor[]; total: number }>('/api/actors', {
      params: { ...(query ? { query } : {}), ...(favorite ? { favorite: 'yes' } : {}) },
    })
    return data
  },
  async setFavorite(id: number, favorite: boolean) {
    const { data } = await http.post<Actor>(`/api/actors/${id}/favorite`, { favorite })
    return data
  },
  async create(payload: {
    avatar: string
    name_cn: string
    name_original: string
    overview?: string
  }) {
    const { data } = await http.post<Actor>('/api/actors', payload)
    return data
  },
  async update(
    id: number,
    payload: { avatar: string; name_cn: string; name_original: string; overview?: string },
  ) {
    const { data } = await http.put<Actor>(`/api/actors/${id}`, payload)
    return data
  },
  async remove(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/actors/${id}`)
    return data
  },
}

export const categoriesApi = {
  async list() {
    const { data } = await http.get<{ items: Category[]; total: number }>('/api/categories')
    return data
  },
  async create(payload: { raw_name: string; display_name: string; visible: boolean }) {
    const { data } = await http.post<Category>('/api/categories', payload)
    return data
  },
  async update(id: number, payload: { raw_name: string; display_name: string; visible: boolean }) {
    const { data } = await http.put<Category>(`/api/categories/${id}`, payload)
    return data
  },
  async remove(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/categories/${id}`)
    return data
  },
  async translate(payload: { provider_id?: number; target_lang?: string; force?: boolean }) {
    const { data } = await http.post<{
      items: Category[]
      updated: number
      provider: string
    }>('/api/categories/translate', payload)
    return data
  },
}

export const librariesApi = {
  async list() {
    const { data } = await http.get<{ items: Library[]; total: number }>('/api/libraries')
    return data
  },
  async create(payload: {
    name: string
    description: string
    storage_id: number
    root_path: string
    scrape_source_id: number
    media_type: 'movie' | 'tv'
  }) {
    const { data } = await http.post<Library>('/api/libraries', payload)
    return data
  },
  async update(
    id: number,
    payload: {
      name: string
      description: string
      storage_id: number
      root_path: string
      scrape_source_id: number
      media_type: 'movie' | 'tv'
    },
  ) {
    const { data } = await http.put<Library>(`/api/libraries/${id}`, payload)
    return data
  },
  async remove(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/libraries/${id}`)
    return data
  },
  async scan(id: number) {
    const { data } = await http.post<{ task_id: string; status: string }>(
      `/api/libraries/${id}/scan`,
    )
    return data
  },
  async scanStatus(id: number) {
    const { data } = await http.get<ScanStatus>(`/api/libraries/${id}/scan/status`)
    return data
  },
}

export const storagesApi = {
  async list() {
    const { data } = await http.get<{
      items: StorageItem[]
      total: number
      schemas: Record<string, { key: string; label: string; placeholder: string }[]>
    }>('/api/storages')
    return data
  },
  async create(payload: {
    name: string
    type: string
    config: Record<string, string>
    enabled: boolean
  }) {
    const { data } = await http.post<StorageItem>('/api/storages', payload)
    return data
  },
  async update(
    id: number,
    payload: { name: string; type: string; config: Record<string, string>; enabled: boolean },
  ) {
    const { data } = await http.put<StorageItem>(`/api/storages/${id}`, payload)
    return data
  },
  async remove(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/storages/${id}`)
    return data
  },
  async test(id: number) {
    const { data } = await http.post<{ ok: boolean; message: string }>(`/api/storages/${id}/test`)
    return data
  },
  async files(id: number, path = '') {
    const { data } = await http.get<{ items: StorageEntry[] }>(`/api/storages/${id}/files`, {
      params: { path },
    })
    return data
  },
}

export const scrapeSourcesApi = {
  async list() {
    const { data } = await http.get<{ items: ScrapeSource[]; total: number }>('/api/scrape-sources')
    return data
  },
  async create(payload: Omit<ScrapeSource, 'id' | 'created_at'>) {
    const { data } = await http.post<ScrapeSource>('/api/scrape-sources', payload)
    return data
  },
  async update(id: number, payload: Omit<ScrapeSource, 'id' | 'created_at'>) {
    const { data } = await http.put<ScrapeSource>(`/api/scrape-sources/${id}`, payload)
    return data
  },
  async remove(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/scrape-sources/${id}`)
    return data
  },
  async test(id: number) {
    const { data } = await http.post<{ ok: boolean; message: string }>(
      `/api/scrape-sources/${id}/test`,
    )
    return data
  },
}

export const subtitleSourcesApi = {
  async list() {
    const { data } = await http.get<{ items: SubtitleSource[]; total: number }>(
      '/api/subtitle-sources',
    )
    return data
  },
  async create(payload: {
    name: string
    type: string
    config: Record<string, string>
    enabled: boolean
  }) {
    const { data } = await http.post<SubtitleSource>('/api/subtitle-sources', payload)
    return data
  },
  async update(
    id: number,
    payload: { name: string; type: string; config: Record<string, string>; enabled: boolean },
  ) {
    const { data } = await http.put<SubtitleSource>(`/api/subtitle-sources/${id}`, payload)
    return data
  },
  async remove(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/subtitle-sources/${id}`)
    return data
  },
  async test(id: number) {
    const { data } = await http.post<{ ok: boolean; message: string }>(
      `/api/subtitle-sources/${id}/test`,
    )
    return data
  },
}

export const translateProvidersApi = {
  async list() {
    const { data } = await http.get<{ items: TranslateProvider[]; total: number }>(
      '/api/translate-providers',
    )
    return data
  },
  async create(payload: {
    name: string
    type: string
    config: Record<string, string>
    enabled: boolean
  }) {
    const { data } = await http.post<TranslateProvider>('/api/translate-providers', payload)
    return data
  },
  async update(
    id: number,
    payload: { name: string; type: string; config: Record<string, string>; enabled: boolean },
  ) {
    const { data } = await http.put<TranslateProvider>(`/api/translate-providers/${id}`, payload)
    return data
  },
  async remove(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/translate-providers/${id}`)
    return data
  },
  async test(id: number) {
    const { data } = await http.post<{ ok: boolean; message: string }>(
      `/api/translate-providers/${id}/test`,
    )
    return data
  },
  async translate(payload: { provider_id?: number; texts: string[]; target_lang?: string }) {
    const { data } = await http.post<{ translations: string[]; target_lang: string }>(
      '/api/translate',
      payload,
    )
    return data
  },
}

export const usersApi = {
  async list() {
    const { data } = await http.get<{ items: User[]; total: number }>('/api/users')
    return data
  },
  async create(payload: {
    username: string
    password: string
    display_name: string
    role: string
    library_ids: number[]
  }) {
    const { data } = await http.post<User>('/api/users', payload)
    return data
  },
  async update(
    id: number,
    payload: { password?: string; display_name: string; role: string; library_ids: number[] },
  ) {
    const { data } = await http.put<User>(`/api/users/${id}`, payload)
    return data
  },
  async remove(id: number) {
    const { data } = await http.delete<{ deleted: boolean }>(`/api/users/${id}`)
    return data
  },
}
