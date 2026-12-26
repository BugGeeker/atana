<template>
  <ModalDialog
    :open="open"
    :title="movie ? `播放 · ${movie.title}` : '播放影片'"
    dialog-class="wide"
    @close="emit('close')"
  >
    <div v-if="movie" class="player">
      <div class="player-bar">
        <div class="seg" role="group" aria-label="播放模式">
          <button
            type="button"
            :class="{ on: mode === 'direct' }"
            :aria-pressed="mode === 'direct'"
            :disabled="probing"
            @click="switchMode('direct')"
          >
            <Icon name="film" :size="13" />
            原视频播放
          </button>
          <button
            type="button"
            :class="{ on: mode === 'transcode' }"
            :aria-pressed="mode === 'transcode'"
            :disabled="probing"
            @click="switchMode('transcode')"
          >
            <Icon name="wave" :size="13" />
            转码播放
          </button>
        </div>
        <span class="file-path" :title="movie.file_path">{{ movie.file_path || '未关联媒体文件' }}</span>
      </div>

      <div class="stage">
        <video
          v-if="ready"
          :key="`${movie.id}-${mode}-${reloadKey}`"
          class="video"
          controls
          playsinline
          preload="metadata"
          @error="onVideoError"
        >
          <source :src="streamUrl" />
          <track
            v-for="(sub, index) in subtitles"
            :key="sub.id"
            kind="subtitles"
            :label="`${sub.title} (${sub.language || 'und'})`"
            :srclang="sub.language || 'und'"
            :src="subtitleUrl(sub)"
            :default="index === 0"
          />
        </video>
        <div v-else-if="probing" class="stage-state">
          <span class="spinner" />
          <p>正在检查媒体流…</p>
        </div>
        <div v-else class="stage-state error">
          <span class="state-icon"><Icon name="alert" :size="24" /></span>
          <p>{{ playbackError || '无法播放该影片' }}</p>
          <small>请确认媒体文件存在于所配置的存储中；转码播放需要服务端已安装 ffmpeg。</small>
          <button type="button" class="replica-btn small" @click="retry">重试</button>
        </div>
      </div>

      <div class="player-foot">
        <span class="foot-item">
          <Icon name="subtitles" :size="13" />
          字幕轨道：{{ subtitles.length }} 条
        </span>
        <span v-if="movie.library_name" class="foot-item">
          <Icon name="layers" :size="13" />
          媒体库：{{ movie.library_name }}
        </span>
        <span v-if="playbackError" class="foot-error">{{ playbackError }}</span>
      </div>
    </div>
  </ModalDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ModalDialog from './ModalDialog.vue'
import Icon from './Icon.vue'
import { useAuthStore } from '../stores/auth'
import type { Movie, Subtitle } from '../types'

const props = defineProps<{
  open: boolean
  movie: Movie | null
  initialMode?: 'direct' | 'transcode'
}>()

const emit = defineEmits<{
  close: []
}>()

const auth = useAuthStore()
const mode = ref<'direct' | 'transcode'>('direct')
const probing = ref(false)
const ready = ref(false)
const reloadKey = ref(0)
const playbackError = ref('')

const subtitles = computed<Subtitle[]>(() => props.movie?.subtitles ?? [])

function streamUrlFor(movieId: number, playerMode: 'direct' | 'transcode') {
  const token = encodeURIComponent(auth.token)
  return `/api/movies/${movieId}/stream?mode=${playerMode}&token=${token}`
}

const streamUrl = computed(() =>
  props.movie ? streamUrlFor(props.movie.id, mode.value) : '',
)

function subtitleUrl(subtitle: Subtitle) {
  const token = encodeURIComponent(auth.token)
  return `/api/subtitles/${subtitle.id}/file?format=vtt&token=${token}`
}

async function probe(playerMode: 'direct' | 'transcode'): Promise<boolean> {
  if (!props.movie) return false
  playbackError.value = ''
  probing.value = true
  ready.value = false
  try {
    const response = await fetch(streamUrlFor(props.movie.id, playerMode), {
      headers: { Range: 'bytes=0-0' },
    })
    if (!response.ok) {
      let message = `无法播放（HTTP ${response.status}）`
      try {
        const payload = (await response.json()) as { error?: string }
        if (payload?.error) message = payload.error
      } catch {
        // 非 JSON 响应时保留状态码提示
      }
      playbackError.value = message
      return false
    }
    return true
  } catch (err) {
    playbackError.value = (err as Error).message || '无法连接到媒体流'
    return false
  } finally {
    probing.value = false
  }
}

async function start(playerMode: 'direct' | 'transcode') {
  mode.value = playerMode
  reloadKey.value += 1
  const ok = await probe(playerMode)
  ready.value = ok
}

async function switchMode(next: 'direct' | 'transcode') {
  if (next === mode.value && ready.value) return
  const ok = await probe(next)
  if (ok) {
    mode.value = next
    reloadKey.value += 1
    ready.value = true
  }
}

function retry() {
  if (!props.movie) return
  void start(mode.value)
}

function onVideoError() {
  if (!playbackError.value) {
    playbackError.value = '浏览器无法解码该视频流，可尝试切换转码播放'
  }
}

function startInitial() {
  if (props.movie) void start(props.initialMode ?? 'direct')
}

watch(
  () => props.open,
  (open) => {
    if (!open) {
      ready.value = false
      probing.value = false
      playbackError.value = ''
      return
    }
    startInitial()
  },
)

watch(
  () => props.movie?.id,
  () => {
    if (props.open && props.movie) startInitial()
  },
)
</script>

<style scoped lang="scss">
.player {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.player-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.seg {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--bg);

  button {
    display: inline-flex;
    height: 30px;
    align-items: center;
    gap: 5px;
    padding: 0 12px;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: var(--muted);
    font-size: var(--text-xs);
    font-weight: 500;
    cursor: pointer;
    transition:
      background-color 0.15s,
      color 0.15s;

    &:hover:not(:disabled) {
      color: var(--text);
    }

    &:disabled {
      opacity: 0.5;
      cursor: default;
    }

    &.on {
      background: var(--control);
      color: var(--text);
      font-weight: 600;
      box-shadow: 0 1px 2px rgba(0, 0, 0, 0.35);
    }
  }
}

.file-path {
  min-width: 0;
  color: var(--muted);
  font-size: var(--text-xs);
  font-family: var(--font-mono);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.stage {
  position: relative;
  display: grid;
  min-height: 320px;
  place-items: center;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: #000;
}

.video {
  display: block;
  width: 100%;
  max-height: 68vh;
  background: #000;
}

.stage-state {
  display: grid;
  place-items: center;
  align-content: center;
  gap: 10px;
  padding: 44px 24px;
  color: var(--muted);
  text-align: center;

  p {
    margin: 0;
    color: var(--text);
    font-size: var(--text-base);
  }

  small {
    max-width: 460px;
    line-height: 1.6;
  }

  .state-icon {
    display: grid;
    width: 54px;
    height: 54px;
    place-items: center;
    border-radius: 16px;
    background: var(--danger-soft);
    color: var(--danger);
  }
}

.player-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 16px;
  color: var(--muted);
  font-size: var(--text-xs);
}

.foot-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.foot-error {
  color: var(--danger);
  overflow-wrap: anywhere;
}
</style>
