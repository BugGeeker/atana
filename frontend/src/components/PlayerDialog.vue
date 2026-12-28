<script setup lang="ts">
import { watch } from 'vue'
import { useRouter } from 'vue-router'
import type { Movie } from '../types'

const props = defineProps<{
  open: boolean
  movie: Movie | null
  initialMode?: 'direct' | 'transcode'
}>()

defineEmits<{ close: [] }>()

const router = useRouter()
let openingMovieId: number | null = null

watch(
  () => [props.open, props.movie?.id, props.initialMode] as const,
  ([open, movieId, mode]) => {
    if (!open || !movieId || openingMovieId === movieId) return
    openingMovieId = movieId
    void router.push({
      name: 'player',
      params: { id: movieId },
      query: mode === 'transcode' ? { mode } : undefined,
    })
  },
  { immediate: true },
)
</script>
