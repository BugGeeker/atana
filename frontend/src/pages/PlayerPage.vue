<template>
  <main class="watch-page" @mousemove="revealControls">
    <video
      v-if="movie && !error"
      ref="video"
      class="watch-video"
      :key="`${movie?.id}-${mode}-${transcodeOffset}-${strmProxyEnabled}`"
      :src="streamUrl"
      preload="metadata"
      playsinline
      autoplay
      @loadedmetadata="onMetadata"
      @timeupdate="updateProgress"
      @durationchange="updateProgress"
      @play="onPlay"
      @pause="onPause"
      @ended="onEnded"
      @volumechange="syncVolume"
      @error="error = '浏览器无法解码该视频流，可尝试转码播放'"
      @click="togglePlayback"
    >
      <track
        v-for="(sub, index) in subtitles"
        :key="sub.key"
        kind="subtitles"
        :label="`${sub.title} (${sub.language || 'und'})`"
        :srclang="sub.language || 'und'"
        :src="sub.url"
        :default="index === 0"
      />
    </video>

    <div v-if="loading || error || !movie" class="watch-message">
      <span v-if="loading" class="spinner" />
      <h2>{{ loading ? '正在载入影片…' : '无法播放' }}</h2>
      <p v-if="error">{{ error }}</p>
      <GkButton v-if="error" class="watch-action" @click="retry">重试</GkButton>
    </div>

    <div class="watch-shade" :class="{ visible: controlsVisible || infoOpen || settingsOpen }">
      <GkButton v-if="muted && playing" class="enable-sound" @click.stop="enableSound">
        <Icon name="volume" :size="18" /> 点击开启声音
      </GkButton>
      <header class="watch-top">
        <GkButton class="watch-icon back-button" aria-label="返回" @click="goBack">
          <Icon name="arrowLeft" :size="20" />
        </GkButton>
        <div class="watch-brand">
          <img
            v-if="logoUrl"
            class="watch-logo"
            :src="logoUrl"
            alt=""
            referrerpolicy="no-referrer"
          />
          <div class="watch-heading">
            <strong>{{ movie?.title || '影片播放' }}</strong>
            <small v-if="movie?.original_title">{{ movie.original_title }}</small>
          </div>
        </div>
        <GkButton class="watch-icon info-button" aria-label="视频信息" @click="toggleInfo">
          <Icon name="infoCircle" :size="19" />
        </GkButton>
      </header>

      <aside v-if="infoOpen" class="info-panel">
        <div class="panel-heading">
          <strong>视频信息</strong
          ><GkButton class="watch-icon" aria-label="关闭视频信息" @click="infoOpen = false">
            <Icon name="x" :size="18" />
          </GkButton>
        </div>
        <div class="info-playback-type">
          播放类型：{{ playbackInfo?.playback_type || fallbackPlaybackType }}
        </div>
        <section class="info-section">
          <h3>播放信息</h3>
          <p>缓冲时长：{{ formatTime(bufferedDuration) }}</p>
          <p>分辨率：{{ resolutionText }}</p>
          <p>码率：{{ formatBitRate(playbackInfo?.video_bitrate) }}</p>
        </section>
        <section class="info-section">
          <h3>媒体流信息</h3>
          <p>封装容器：{{ playbackInfo?.container || '—' }}</p>
          <p>文件大小：{{ formatFileSize(playbackInfo?.file_size || movie?.file_size || 0) }}</p>
          <div class="stream-columns">
            <div>
              <h4><Icon name="movie" :size="15" /> 视频</h4>
              <p>编码：{{ playbackInfo?.video_codec || '—' }}</p>
              <p>动态范围：{{ playbackInfo?.video_range || movie?.video_range || '—' }}</p>
              <p>分辨率：{{ resolutionText }}</p>
              <p>码率：{{ formatBitRate(playbackInfo?.video_bitrate) }}</p>
              <p>帧率：{{ playbackInfo?.frame_rate ? `${playbackInfo.frame_rate} fps` : '—' }}</p>
              <p>位深度：{{ playbackInfo?.bit_depth ? `${playbackInfo.bit_depth} bit` : '—' }}</p>
              <p>像素格式：{{ playbackInfo?.pixel_format || '—' }}</p>
            </div>
            <div>
              <h4><Icon name="music" :size="15" /> 音频</h4>
              <p>编码：{{ playbackInfo?.audio_codec || '—' }}</p>
              <p>声道：{{ playbackInfo?.audio_channels || '—' }}</p>
              <p>码率：{{ formatBitRate(playbackInfo?.audio_bitrate) }}</p>
              <p>
                采样率：{{ playbackInfo?.sample_rate ? `${playbackInfo.sample_rate} Hz` : '—' }}
              </p>
            </div>
          </div>
          <p v-if="infoLoading" class="info-loading">正在读取媒体流信息…</p>
        </section>
      </aside>

      <aside v-if="settingsOpen" class="settings-panel">
        <strong>播放设置</strong>
        <label
          >播放模式
          <gk-select
            class="player-select"
            :model-value="mode"
            @change="changeMode($event as 'direct' | 'transcode')"
          >
            <gk-select-option value="direct">原视频播放</gk-select-option>
            <gk-select-option value="transcode">转码播放</gk-select-option>
          </gk-select>
        </label>
        <label
          >播放速度
          <gk-select class="player-select" v-model.number="speed" @change="setSpeed">
            <gk-select-option v-for="rate in rates" :key="rate" :value="rate">
              {{ rate }}×
            </gk-select-option>
          </gk-select>
        </label>
      </aside>

      <footer class="watch-controls">
        <input
          class="seek-bar"
          type="range"
          min="0"
          :max="duration || 0"
          step="0.1"
          :value="currentTime"
          aria-label="播放进度"
          @input="previewSeek"
          @change="seek"
        />
        <div class="control-row">
          <div class="control-group">
            <GkButton
              class="watch-icon"
              :aria-label="playing ? '暂停' : '播放'"
              @click="togglePlayback"
            >
              <Icon :name="playing ? 'playerPauseFilled' : 'playerPlayFilled'" filled :size="19" />
            </GkButton>
            <GkButton class="watch-icon skip" aria-label="快退 10 秒" @click="skip(-10)">
              <Icon name="rewindBackward10" :size="19" />
            </GkButton>
            <GkButton class="watch-icon skip" aria-label="快进 10 秒" @click="skip(10)">
              <Icon name="rewindForward10" :size="19" />
            </GkButton>
            <span class="time-readout"
              >{{ formatTime(currentTime) }} / {{ formatTime(duration) }}</span
            >
          </div>
          <div class="control-group right-controls">
            <GkButton
              v-if="isStrmMovie && strmTarget && mode === 'direct'"
              class="watch-icon"
              :aria-label="strmProxyEnabled ? '切换为 STRM 直连播放' : '切换为代理播放'"
              @click="toggleStrmProxy"
            >
              <Icon :name="strmProxyEnabled ? 'cloudDataConnection' : 'cloud'" :size="19" />
            </GkButton>
            <GkButton class="watch-text" @click="cycleSpeed">{{ speed }}×</GkButton>
            <GkDropdownMenu :items="subtitleItems" placement="right" @select="selectSubtitle">
              <template #trigger>
                <GkButton
                  class="watch-icon track-select"
                  :aria-label="selectedSubtitle === '-1' ? '开启字幕' : '关闭字幕'"
                  aria-haspopup="menu"
                >
                  <Icon
                    :name="selectedSubtitle === '-1' ? 'subtitlesOff' : 'subtitles'"
                    :size="19"
                  />
                </GkButton>
              </template>
            </GkDropdownMenu>
            <GkDropdownMenu :items="audioItems" placement="right" @select="selectAudio">
              <template #trigger>
                <GkButton
                  class="watch-icon track-select"
                  aria-label="音轨选择"
                  aria-haspopup="menu"
                >
                  <Icon name="music" :size="19" />
                </GkButton>
              </template>
            </GkDropdownMenu>
            <GkButton class="watch-icon" aria-label="设置" @click="settingsOpen = !settingsOpen">
              <Icon name="settings" :size="19" />
            </GkButton>
            <div class="volume-control">
              <GkButton class="watch-icon" aria-label="静音/取消静音" @click="toggleMute">
                <Icon :name="muted || volume === 0 ? 'volumeOff' : 'volume'" :size="19" />
              </GkButton>
              <div class="volume-popover">
                <input
                  v-model.number="volume"
                  class="vertical-volume"
                  type="range"
                  min="0"
                  max="1"
                  step="0.05"
                  aria-label="音量"
                  @input="setVolume"
                />
              </div>
            </div>
            <GkButton class="watch-icon" aria-label="画中画" @click="togglePip">
              <Icon name="pictureInPicture" :size="19" />
            </GkButton>
            <GkButton
              class="watch-icon"
              :aria-label="fullscreen ? '退出全屏' : '全屏'"
              @click="toggleFullscreen"
            >
              <Icon :name="fullscreen ? 'arrowsMinimize' : 'arrowsMaximize'" :size="19" />
            </GkButton>
          </div>
        </div>
      </footer>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import GkButton from '../components/geek-ui/GkButton.vue'
import GkDropdownMenu, { type GkDropdownItem } from '../components/geek-ui/GkDropdownMenu.vue'
import { moviesApi } from '../services/api'
import { useAuthStore } from '../stores/auth'
import { mediaUrl } from '../utils/format'
import type { AudioStream, EmbeddedSubtitle, Movie, PlaybackInfo, Subtitle } from '../types'

type PlayerSubtitle = { key: string; title: string; language: string; url: string }

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const movie = ref<Movie | null>(null)
const video = ref<HTMLVideoElement | null>(null)
const loading = ref(true)
const error = ref('')
const mode = ref<'direct' | 'transcode'>(route.query.mode === 'transcode' ? 'transcode' : 'direct')
const strmTarget = ref('')
const strmProxyEnabled = ref(false)
const playing = ref(false)
const fullscreen = ref(false)
const duration = ref(0)
const currentTime = ref(0)
const transcodeOffset = ref(0)
const speed = ref(1)
const volume = ref(1)
const muted = ref(false)
const selectedSubtitle = ref('-1')
const audioTracks = ref<AudioStream[]>([])
const selectedAudioIndex = ref<number | null>(null)
const controlsVisible = ref(true)
const infoOpen = ref(false)
const settingsOpen = ref(false)
const playbackInfo = ref<PlaybackInfo | null>(null)
const infoLoading = ref(false)
const resumePosition = ref<number | null>(null)
const progressRestored = ref(false)
const embeddedSubtitles = ref<EmbeddedSubtitle[]>([])
const rates = [0.5, 0.75, 1, 1.25, 1.5, 1.75, 2]
let controlsTimer: ReturnType<typeof setTimeout> | undefined
let progressSaveQueue = Promise.resolve()
let lastProgressSavedAt = 0
let lastProgressSavedPosition = 0

const subtitles = computed<PlayerSubtitle[]>(() => {
  const id = movie.value?.id
  if (!id) return []
  const external = (movie.value?.subtitles ?? []).map((sub: Subtitle) => ({
    key: `external-${sub.id}`,
    title: sub.title,
    language: sub.language || '',
    url: subtitleUrl(sub),
  }))
  const embedded = embeddedSubtitles.value.map((sub) => ({
    key: `embedded-${sub.index}`,
    title: sub.title,
    language: sub.language || '',
    url: moviesApi.embeddedSubtitleUrl(id, sub.index, auth.token),
  }))
  return [...external, ...embedded]
})
const subtitleItems = computed<GkDropdownItem[]>(() => [
  { label: '字幕关', value: '-1' },
  ...subtitles.value.map((sub, index) => ({
    label: `${sub.title}${sub.language ? ` · ${sub.language}` : ''}`,
    value: String(index),
  })),
])
const audioItems = computed<GkDropdownItem[]>(() => [
  { label: '原视频默认音轨', value: 'direct' },
  { label: '默认音轨（兼容转码）', value: 'default' },
  ...audioTracks.value.map((track) => ({
    label: `${track.title}${track.language ? ` · ${track.language}` : ''}`,
    value: String(track.index),
  })),
])
const logoUrl = computed(() => mediaUrl(movie.value?.logo))
const isStrmMovie = computed(() => movie.value?.file_path.toLowerCase().endsWith('.strm') ?? false)
const fallbackPlaybackType = computed(() => {
  if (mode.value === 'transcode') return '转码播放'
  return movie.value?.file_path.toLowerCase().endsWith('.strm') ? 'STRM 直连播放' : '原视频直连播放'
})
const resolutionText = computed(() => {
  const width = playbackInfo.value?.width || movie.value?.width || 0
  const height = playbackInfo.value?.height || movie.value?.height || 0
  return width && height ? `${width} x ${height}` : '—'
})
const bufferedDuration = computed(() => {
  void currentTime.value
  const element = video.value
  if (!element || element.buffered.length === 0) return 0
  for (let index = 0; index < element.buffered.length; index++) {
    const start = element.buffered.start(index)
    const end = element.buffered.end(index)
    if (element.currentTime >= start && element.currentTime <= end)
      return Math.max(0, end - element.currentTime)
  }
  return 0
})
const streamUrl = computed(() => {
  if (!movie.value) return ''
  const start =
    mode.value === 'transcode' && transcodeOffset.value > 0
      ? `&start=${Math.floor(transcodeOffset.value)}`
      : ''
  const audio =
    mode.value === 'transcode' && selectedAudioIndex.value !== null
      ? `&audio=${selectedAudioIndex.value}`
      : ''
  if (mode.value === 'direct' && isStrmMovie.value && strmTarget.value && !strmProxyEnabled.value) {
    return strmTarget.value
  }
  return `/api/movies/${movie.value.id}/stream?mode=${mode.value}&token=${encodeURIComponent(auth.token)}${start}${audio}`
})

function subtitleUrl(sub: Subtitle) {
  return `/api/subtitles/${sub.id}/file?format=vtt&token=${encodeURIComponent(auth.token)}`
}

async function load() {
  loading.value = true
  error.value = ''
  resumePosition.value = null
  progressRestored.value = false
  try {
    const movieId = Number(route.params.id)
    const [loadedMovie, progress, embedded, audio] = await Promise.all([
      moviesApi.get(movieId),
      moviesApi.getProgress(movieId),
      moviesApi.embeddedSubtitles(movieId).catch(() => []),
      moviesApi.audioTracks(movieId).catch(() => []),
    ])
    movie.value = loadedMovie
    strmTarget.value = ''
    strmProxyEnabled.value = false
    if (loadedMovie.file_path.toLowerCase().endsWith('.strm')) {
      strmTarget.value = await moviesApi.strmTarget(movieId).catch(() => '')
    }
    embeddedSubtitles.value = embedded
    audioTracks.value = audio
    selectedAudioIndex.value = progress?.audio_stream_index ?? null
    if (selectedAudioIndex.value !== null) mode.value = 'transcode'
    if (progress?.subtitle_track) {
      const subtitleIndex = subtitles.value.findIndex(
        (item) => item.key === progress.subtitle_track,
      )
      selectedSubtitle.value = subtitleIndex >= 0 ? String(subtitleIndex) : '-1'
    } else {
      selectedSubtitle.value = '-1'
    }
    if (progress && progress.status !== 'completed' && progress.position > 0) {
      resumePosition.value = progress.position
      if (mode.value === 'transcode') {
        transcodeOffset.value = progress.position
        currentTime.value = progress.position
      }
    }
  } catch (cause) {
    error.value = (cause as Error).message || '影片信息加载失败'
  } finally {
    loading.value = false
  }
}

function saveProgress(status: 'playing' | 'paused' | 'completed', position = currentTime.value) {
  if (!movie.value || !Number.isFinite(position)) return
  const movieId = movie.value.id
  const payload = {
    position: Math.max(0, position),
    duration: Number.isFinite(duration.value) ? Math.max(0, duration.value) : 0,
    status,
    subtitle_track:
      selectedSubtitle.value === '-1'
        ? ''
        : (subtitles.value[Number(selectedSubtitle.value)]?.key ?? ''),
    audio_stream_index: selectedAudioIndex.value,
  }
  progressSaveQueue = progressSaveQueue
    .catch(() => undefined)
    .then(() => moviesApi.saveProgress(movieId, payload).then(() => undefined))
  lastProgressSavedAt = Date.now()
  lastProgressSavedPosition = payload.position
}

function onPlay() {
  playing.value = true
  saveProgress('playing')
  revealControls()
}

function onPause() {
  playing.value = false
  saveProgress('paused')
}

function onEnded() {
  playing.value = false
  currentTime.value = duration.value
  saveProgress('completed', duration.value)
}

function goBack() {
  saveProgress('paused')
  if (window.history.length > 1) router.back()
  else void router.push('/movies')
}

function enableSound() {
  const element = video.value
  if (!element) return
  element.muted = false
  if (element.volume === 0) element.volume = 1
  muted.value = false
  volume.value = element.volume
}

function togglePlayback() {
  const element = video.value
  if (!element) return
  if (element.paused) {
    enableSound()
    void element.play().catch(() => {
      error.value = '视频无法开始播放'
    })
  } else if (element.muted) {
    enableSound()
  } else element.pause()
}

function skip(delta: number) {
  seekTo(currentTime.value + delta)
}

function previewSeek(event: Event) {
  currentTime.value = Math.max(
    0,
    Math.min(duration.value || Infinity, Number((event.target as HTMLInputElement).value)),
  )
}

function seek(event: Event) {
  seekTo(Number((event.target as HTMLInputElement).value))
}

function seekTo(position: number) {
  const target = Math.max(0, Math.min(duration.value || Infinity, position))
  if (mode.value === 'transcode') {
    transcodeOffset.value = target
    currentTime.value = target
    return
  }
  if (!video.value) return
  video.value.currentTime = target
  currentTime.value = video.value.currentTime
}

function updateProgress() {
  if (!video.value) return
  const streamTime = video.value.currentTime || 0
  currentTime.value = mode.value === 'transcode' ? transcodeOffset.value + streamTime : streamTime
  // 转码输出是非 seekable 的 fragmented MP4，浏览器可能把当前收到的片段长度
  // 当作总时长；优先使用影片库中由源媒体探测得到的完整时长。
  const sourceDuration = movie.value?.duration ?? 0
  duration.value =
    mode.value === 'transcode' && sourceDuration > 0
      ? sourceDuration
      : Number.isFinite(video.value.duration)
        ? video.value.duration
        : 0
  if (
    playing.value &&
    (Date.now() - lastProgressSavedAt >= 5000 ||
      Math.abs(currentTime.value - lastProgressSavedPosition) >= 5)
  ) {
    saveProgress('playing', currentTime.value)
  }
}

function formatTime(value: number) {
  if (!Number.isFinite(value) || value < 0) return '00:00'
  const total = Math.floor(value)
  const hours = Math.floor(total / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  const seconds = total % 60
  return hours
    ? `${hours}:${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
    : `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
}

function formatBitRate(value?: number) {
  return value && value > 0 ? `${(value / 1_000_000).toFixed(2)} Mbps` : '—'
}

function formatFileSize(value: number) {
  if (!value || value <= 0) return '—'
  if (value < 1024) return `${value} B`
  const units = ['KB', 'MB', 'GB', 'TB']
  let size = value / 1024
  let unit = 0
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024
    unit++
  }
  return `${size.toFixed(2)} ${units[unit]}`
}

async function toggleInfo() {
  infoOpen.value = !infoOpen.value
  if (!infoOpen.value || !movie.value) return
  infoLoading.value = true
  try {
    playbackInfo.value = await moviesApi.playbackInfo(movie.value.id, mode.value)
  } catch {
    playbackInfo.value = null
  } finally {
    infoLoading.value = false
  }
}

function syncTracks() {
  const tracks = video.value?.textTracks
  if (!tracks) return
  for (let index = 0; index < tracks.length; index++)
    tracks[index].mode = index === Number(selectedSubtitle.value) ? 'showing' : 'disabled'
  updateProgress()
}

async function onMetadata() {
  const element = video.value
  if (!element) return
  if (mode.value === 'transcode' && !movie.value?.duration) {
    try {
      movie.value = await moviesApi.get(Number(route.params.id))
    } catch {
      /* duration refresh is optional; playback can continue */
    }
  }
  updateProgress()
  if (!progressRestored.value) {
    const position = resumePosition.value
    if (position !== null && position < Math.max(0, duration.value - 3)) {
      const target = Math.min(position, Math.max(0, duration.value - 1))
      if (mode.value === 'transcode') {
        if (Math.abs(transcodeOffset.value - target) > 1) transcodeOffset.value = target
        currentTime.value = target
      } else {
        element.currentTime = target
        currentTime.value = element.currentTime
      }
    }
    progressRestored.value = true
  }
  syncTracks()
  if (!element.paused) return
  try {
    await element.play()
  } catch {
    // 若浏览器因自动播放策略拦截带声音播放，静音后再启动视频。
    element.muted = true
    muted.value = true
    try {
      await element.play()
    } catch {
      /* 媒体源自身不可播放时由 error 事件反馈 */
    }
  }
}

function selectSubtitle(item: GkDropdownItem) {
  selectedSubtitle.value = String(item.value)
  syncTracks()
  saveProgress(playing.value ? 'playing' : 'paused')
}

function selectAudio(item: GkDropdownItem) {
  const raw = String(item.value)
  const position = currentTime.value
  if (raw === 'direct') {
    selectedAudioIndex.value = null
    mode.value = 'direct'
    transcodeOffset.value = 0
  } else {
    const next =
      raw === 'default'
        ? ((audioTracks.value.find((track) => track.is_default) ?? audioTracks.value[0])?.index ??
          null)
        : Number(raw)
    selectedAudioIndex.value = next
    mode.value = 'transcode'
    transcodeOffset.value = position
  }
  saveProgress(playing.value ? 'playing' : 'paused', position)
}

function setSpeed() {
  if (video.value) video.value.playbackRate = speed.value
}
function cycleSpeed() {
  const index = rates.indexOf(speed.value)
  speed.value = rates[(index + 1) % rates.length]
  setSpeed()
}
function syncVolume() {
  if (!video.value) return
  volume.value = video.value.volume
  muted.value = video.value.muted
}
function setVolume() {
  if (!video.value) return
  video.value.volume = volume.value
  video.value.muted = volume.value === 0
  muted.value = video.value.muted
}
function toggleMute() {
  if (!video.value) return
  if (video.value.muted || video.value.volume === 0) {
    video.value.muted = false
    if (video.value.volume === 0) {
      volume.value = 0.7
      video.value.volume = 0.7
    }
  } else video.value.muted = true
  muted.value = video.value.muted
}

async function togglePip() {
  const element = video.value as
    (HTMLVideoElement & { requestPictureInPicture?: () => Promise<PictureInPictureWindow> }) | null
  if (!element?.requestPictureInPicture) return
  try {
    if (document.pictureInPictureElement) await document.exitPictureInPicture()
    else await element.requestPictureInPicture()
  } catch {
    /* 浏览器或视频格式不支持时不打断播放 */
  }
}

function syncFullscreen() {
  fullscreen.value = Boolean(document.fullscreenElement)
}

async function toggleFullscreen() {
  try {
    if (document.fullscreenElement) await document.exitFullscreen()
    else await document.querySelector('.watch-page')?.requestFullscreen()
    syncFullscreen()
  } catch {
    /* 全屏权限不可用时保留页面内播放 */
  }
}

async function toggleStrmProxy() {
  if (!strmTarget.value || mode.value !== 'direct') return
  resumePosition.value = currentTime.value
  progressRestored.value = false
  strmProxyEnabled.value = !strmProxyEnabled.value
  await nextTick()
}

async function changeMode(next: 'direct' | 'transcode') {
  if (next === mode.value) return
  const time = currentTime.value
  const wasPlaying = Boolean(video.value && !video.value.paused)
  mode.value = next
  if (next === 'transcode') transcodeOffset.value = time
  else transcodeOffset.value = 0
  await nextTick()
  if (next === 'direct' && video.value) {
    video.value.currentTime = time
    if (wasPlaying) void video.value.play().catch(() => undefined)
  }
}

function retry() {
  void load()
}
function revealControls() {
  controlsVisible.value = true
  if (controlsTimer) clearTimeout(controlsTimer)
  if (playing.value && !infoOpen.value && !settingsOpen.value)
    controlsTimer = setTimeout(() => {
      controlsVisible.value = false
    }, 2600)
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    if (infoOpen.value || settingsOpen.value) {
      infoOpen.value = false
      settingsOpen.value = false
    } else goBack()
  } else if (
    event.code === 'Space' &&
    !(event.target instanceof HTMLInputElement || event.target instanceof HTMLSelectElement)
  ) {
    event.preventDefault()
    togglePlayback()
  } else if (event.key === 'ArrowLeft') skip(-10)
  else if (event.key === 'ArrowRight') skip(10)
}

watch(
  () => route.params.id,
  () => {
    void load()
  },
)
onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  window.addEventListener('beforeunload', onBeforeUnload)
  document.addEventListener('fullscreenchange', syncFullscreen)
  syncFullscreen()
  void load()
})
onBeforeUnmount(() => {
  saveProgress('paused')
  window.removeEventListener('keydown', onKeydown)
  window.removeEventListener('beforeunload', onBeforeUnload)
  document.removeEventListener('fullscreenchange', syncFullscreen)
  if (controlsTimer) clearTimeout(controlsTimer)
})

function onBeforeUnload() {
  saveProgress('paused')
}
</script>

<style scoped lang="scss">
.watch-page {
  position: fixed;
  inset: 0;
  z-index: 200;
  display: grid;
  overflow: hidden;
  place-items: center;
  background: #000;
  color: #f5f5f5;
  font-family: inherit;
}

.watch-video {
  width: 100%;
  height: 100%;
  background: #000;
  object-fit: contain;
}

.watch-shade {
  position: absolute;
  inset: 0;
  pointer-events: none;
  opacity: 0;
  background: linear-gradient(#0009, transparent 18%, transparent 72%, #000c);
  transition: opacity 0.18s ease;
}

.watch-shade.visible,
.watch-page:hover .watch-shade,
.watch-page:focus-within .watch-shade {
  opacity: 1;
}

.watch-top,
.watch-controls,
.info-panel,
.settings-panel,
.enable-sound {
  pointer-events: auto;
}

.enable-sound {
  position: absolute;
  top: 50%;
  left: 50%;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 18px;
  border: 1px solid #ffffff35;
  border-radius: 999px;
  background: #111d;
  color: #fff;
  font: inherit;
  cursor: pointer;
  transform: translate(-50%, -50%);
}

.watch-top {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  display: flex;
  min-height: 64px;
  align-items: center;
  gap: 12px;
  padding: 8px 18px;
}

.watch-brand {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 10px;
}

.watch-logo {
  display: block;
  width: auto;
  height: 34px;
  flex: 0 0 auto;
  object-fit: contain;
  object-position: left center;
}

.watch-heading {
  display: grid;
  gap: 2px;
  min-width: 0;
}

.watch-heading strong {
  overflow: hidden;
  font-size: 16px;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.watch-heading small {
  color: #ccc;
  font-size: 12px;
}

.info-button {
  margin-left: auto;
}

.watch-icon,
.watch-text {
  display: inline-flex;
  min-width: 34px;
  height: 36px;
  align-items: center;
  justify-content: center;
  gap: 2px;
  padding: 0 7px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: #f5f5f5;
  font: inherit;
  font-size: 19px;
  cursor: pointer;
}

.watch-icon:hover,
.watch-text:hover {
  background: #ffffff20;
}

.watch-icon small {
  font-size: 9px;
}

.watch-controls {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  padding: 0 14px 12px;
}

.seek-bar {
  display: block;
  width: 100%;
  height: 4px;
  margin: 0 0 8px;
  accent-color: #eee;
  cursor: pointer;
}

.control-row,
.control-group {
  display: flex;
  align-items: center;
}

.control-row {
  justify-content: space-between;
  gap: 10px;
}

.control-group {
  gap: 6px;
}

.time-readout {
  margin-left: 6px;
  color: #eee;
  font-size: 14px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.watch-text {
  min-width: 42px;
  font-size: 13px;
}
.settings-panel .player-select {
  width: 180px;
  flex: 0 0 auto;
}
.settings-panel .player-select :deep(.gk-select-trigger) {
  min-height: 34px;
  padding: 0 8px;
  border: 0;
  border-radius: 4px;
  background: #2a2a2a;
  color: #f5f5f5;
  font: inherit;
  font-size: 12px;
}

.volume-control {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

.volume-popover {
  position: absolute;
  z-index: 3;
  bottom: 100%;
  left: 50%;
  display: flex;
  width: 42px;
  height: 126px;
  align-items: center;
  justify-content: center;
  border: 1px solid #ffffff24;
  border-radius: 8px;
  background: #171717ed;
  opacity: 0;
  pointer-events: none;
  transform: translate(-50%, 5px);
  transition:
    opacity 0.14s ease,
    transform 0.14s ease;
}

.volume-control:hover .volume-popover {
  opacity: 1;
  pointer-events: auto;
  transform: translate(-50%, 0);
}

.vertical-volume {
  width: 8px;
  height: 96px;
  margin: 0;
  accent-color: #eee;
  cursor: pointer;
  writing-mode: vertical-lr;
  direction: rtl;
}

.info-panel,
.settings-panel {
  position: absolute;
  right: 20px;
  bottom: 68px;
  width: min(560px, calc(100vw - 32px));
  max-height: min(72dvh, 620px);
  overflow: auto;
  padding: 16px;
  border: 1px solid #ffffff24;
  border-radius: 22px;
  background: #10110ff0;
  box-shadow: 0 12px 40px #0008;
  backdrop-filter: blur(14px);
}

.info-panel {
  top: 76px;
  bottom: auto;
}

.panel-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.panel-heading .watch-icon {
  font-size: 22px;
}

.info-playback-type {
  margin: 10px 0 18px;
  color: #ddd;
  font-size: 14px;
}

.info-section {
  display: grid;
  gap: 3px;
  margin-top: 16px;
  color: #d0d0d0;
  font-size: 13px;
}

.info-section h3 {
  margin: 0 0 3px;
  color: #eee;
  font-size: 14px;
  font-weight: 600;
}

.info-section p {
  margin: 0;
  overflow-wrap: anywhere;
}

.stream-columns {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
  margin-top: 5px;
}

.stream-columns > div {
  min-width: 0;
}

.stream-columns h4 {
  display: flex;
  align-items: center;
  gap: 7px;
  margin: 0 0 6px;
  color: #eee;
  font-size: 13px;
  font-weight: 500;
}

.info-loading {
  margin-top: 8px !important;
  color: #999;
}

.settings-panel {
  display: grid;
  gap: 14px;
}

.settings-panel label {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  color: #ccc;
  font-size: 13px;
}

.watch-message {
  position: absolute;
  z-index: 2;
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 24px;
  color: #ddd;
  text-align: center;
}

.watch-message h2,
.watch-message p {
  margin: 0;
}

.watch-message h2 {
  font-size: 18px;
}

.watch-message p {
  color: #aaa;
}

.watch-action {
  padding: 8px 16px;
  border: 1px solid #555;
  border-radius: 6px;
  background: #222;
  color: white;
  cursor: pointer;
}

@media (max-width: 680px) {
  .watch-top {
    min-height: 54px;
    padding: 6px 8px;
  }

  .watch-logo {
    width: min(100px, 24vw);
    height: 28px;
  }

  .watch-brand {
    gap: 7px;
  }

  .watch-controls {
    padding: 0 8px 8px;
  }

  .control-row {
    align-items: flex-start;
    flex-direction: column;
  }

  .control-row,
  .control-group {
    gap: 4px;
  }

  .control-group {
    flex-wrap: wrap;
  }

  .right-controls {
    align-self: flex-end;
  }

  .time-readout {
    font-size: 11px;
  }

  .volume-control input {
    width: 48px;
  }
}
</style>
