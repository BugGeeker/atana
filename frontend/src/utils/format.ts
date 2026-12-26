export function formatDate(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(date)
}

export function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(date)
}

export function formatFileSize(bytes?: number): string {
  if (!bytes || bytes <= 0) return '—'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let value = bytes
  let index = 0
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024
    index++
  }
  return `${value.toFixed(value >= 10 || index === 0 ? 0 : 1)} ${units[index]}`
}

export function formatDuration(seconds?: number): string {
  if (!seconds || seconds <= 0) return '—'
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (hours > 0) return `${hours} 小时 ${minutes} 分`
  return `${minutes} 分钟`
}

export function formatRating(value?: number): string {
  if (!value) return '—'
  return value.toFixed(1)
}

export function avatarInitial(name: string): string {
  return (name || '?').trim().slice(0, 1).toUpperCase()
}

export function codeParts(code: string): [string, string] {
  if (!code) return ['ATANA', '']
  const match = code.match(/^(.*?)-?(\d+)$/)
  return match ? [match[1], match[2]] : [code, '']
}

const ASSET_VERSION = '2'

export function mediaUrl(path?: string): string {
  if (!path) return ''
  if (/^(https?:)?\/\//.test(path) || path.startsWith('data:')) return path
  const normalized = path.startsWith('/') ? path : `/${path}`
  if (normalized.startsWith('/covers/')) return `${normalized}?v=${ASSET_VERSION}`
  return normalized
}

export function prettyJson(value: Record<string, string>): string {
  return Object.entries(value)
    .filter(([, v]) => v)
    .map(([k, v]) => `${k}=${v}`)
    .join(' · ')
}

export interface FieldDef {
  key: string
  label: string
  placeholder?: string
  secret?: boolean
  target?: 'config' | 'apiKey' | 'baseUrl'
}

export const storageTypeLabels: Record<string, string> = {
  local: '本地存储',
  smb: 'SMB / NAS',
  openlist: 'OpenList',
  alist: 'Alist',
  aliyun: '阿里云盘',
  '115': '115 网盘',
  guangya: '光鸭云盘',
}

export const storageFields: Record<string, FieldDef[]> = {
  local: [{ key: 'root', label: '根目录', placeholder: '如 ./data/media' }],
  smb: [
    { key: 'host', label: '主机', placeholder: '192.168.1.10' },
    { key: 'port', label: '端口', placeholder: '445' },
    { key: 'share', label: '共享名', placeholder: 'media' },
    { key: 'root', label: '共享内根路径', placeholder: '可选，如 movies' },
    { key: 'username', label: '用户名' },
    { key: 'password', label: '密码', secret: true },
    { key: 'domain', label: '域', placeholder: '可选' },
  ],
  openlist: [
    { key: 'base_url', label: '服务地址', placeholder: 'http://127.0.0.1:5244' },
    { key: 'token', label: '令牌', secret: true },
    { key: 'root', label: '根路径', placeholder: '可选，如 /媒体' },
  ],
  alist: [
    { key: 'base_url', label: '服务地址', placeholder: 'http://127.0.0.1:5244' },
    { key: 'token', label: '令牌', secret: true },
    { key: 'root', label: '根路径', placeholder: '可选，如 /媒体' },
  ],
  aliyun: [
    { key: 'access_token', label: '访问令牌', secret: true },
    { key: 'drive_id', label: '网盘 ID', placeholder: '留空自动获取默认网盘' },
    { key: 'base_url', label: '接口地址', placeholder: 'https://openapi.alipan.com' },
  ],
  '115': [
    { key: 'cookie', label: 'Cookie', secret: true },
    { key: 'cid', label: '根目录 CID', placeholder: '0' },
    { key: 'base_url', label: '接口地址', placeholder: 'https://webapi.115.com' },
  ],
  guangya: [
    { key: 'base_url', label: '接口地址' },
    { key: 'token', label: '访问令牌', secret: true },
    { key: 'root_id', label: '根目录 ID', placeholder: '0' },
  ],
}

export const scrapeTypeLabels: Record<string, string> = {
  tmdb: 'TheMovieDB',
  tvdb: 'TheTvDB',
  stash: '自定义刮削源 (Stash CommunityScrapers)',
}

export const scrapeFields: Record<string, FieldDef[]> = {
  tmdb: [
    { key: 'api_key', label: 'API Key', target: 'apiKey', secret: true },
    { key: 'access_token', label: 'Access Token（可选，优先于 API Key）', secret: true },
    { key: 'base_url', label: '接口地址', target: 'baseUrl', placeholder: 'https://api.themoviedb.org/3' },
    { key: 'language', label: '语言', placeholder: 'zh-CN' },
  ],
  tvdb: [
    { key: 'api_key', label: 'API Key', target: 'apiKey', secret: true },
    { key: 'base_url', label: '接口地址', target: 'baseUrl', placeholder: 'https://api4.thetvdb.com/v4' },
    { key: 'language', label: '语言', placeholder: 'zho' },
  ],
  stash: [
    { key: 'scraper_dir', label: '刮削器目录', placeholder: './scrapers' },
    { key: 'scraper', label: '刮削器名称', placeholder: 'YAML 中的 name，留空取第一个' },
    { key: 'base_url', label: '站点基地址（可选）', target: 'baseUrl' },
    { key: 'yaml', label: '内联 YAML（可选）', placeholder: '直接粘贴 CommunityScrapers YAML' },
  ],
}

export const subtitleTypeLabels: Record<string, string> = {
  thunder: 'Thunder（迅雷字幕）',
  subtitlecat: 'Subtitle Cat',
  custom: '自定义字幕源',
}

export const subtitleFields: Record<string, FieldDef[]> = {
  thunder: [{ key: 'base_url', label: '接口地址（可选）', placeholder: '默认使用迅雷字幕接口' }],
  subtitlecat: [{ key: 'base_url', label: '站点地址', placeholder: 'https://subtitlecat.com' }],
  custom: [
    { key: 'search_url', label: '搜索地址模板', placeholder: 'https://example.com/search?q={query}' },
    { key: 'api_key', label: 'API Key（可选）', secret: true },
  ],
}

export const translateTypeLabels: Record<string, string> = {
  google: 'Google 翻译',
  microsoft: '微软翻译',
  baidu: '百度翻译',
  youdao: '有道翻译',
  ai: 'AI 翻译（OpenAI 兼容）',
}

export const translateFields: Record<string, FieldDef[]> = {
  google: [{ key: 'base_url', label: '接口地址（可选）', placeholder: 'https://translate.googleapis.com' }],
  microsoft: [
    { key: 'api_key', label: 'API Key', secret: true },
    { key: 'region', label: '区域', placeholder: 'eastasia' },
    { key: 'endpoint', label: '接口地址（可选）' },
  ],
  baidu: [
    { key: 'app_id', label: 'APP ID' },
    { key: 'secret_key', label: '密钥', secret: true },
    { key: 'base_url', label: '接口地址（可选）' },
  ],
  youdao: [
    { key: 'app_key', label: 'App Key' },
    { key: 'app_secret', label: 'App Secret', secret: true },
    { key: 'base_url', label: '接口地址（可选）' },
  ],
  ai: [
    { key: 'base_url', label: '接口地址', placeholder: 'https://api.openai.com/v1' },
    { key: 'api_key', label: 'API Key', secret: true },
    { key: 'model', label: '模型', placeholder: 'gpt-4o-mini' },
  ],
}
