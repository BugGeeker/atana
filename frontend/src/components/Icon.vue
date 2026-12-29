<template>
  <component
    :is="icons[name as IconName]"
    class="icon"
    :size="size"
    :stroke-width="strokeWidth"
    :fill="filled ? 'currentColor' : 'none'"
    aria-hidden="true"
  />
</template>

<script setup lang="ts">
import {
  IconAlertTriangle,
  IconArrowLeft,
  IconArrowRight,
  IconCalendar,
  IconCheck,
  IconCheckbox,
  IconChevronDown,
  IconChevronLeft,
  IconChevronRight,
  IconClock,
  IconCopy,
  IconDeviceDesktop,
  IconDeviceFloppy,
  IconDownload,
  IconEdit,
  IconEye,
  IconFilter,
  IconFolder,
  IconFolders,
  IconGlobe,
  IconHash,
  IconHeart,
  IconHistory,
  IconLanguage,
  IconLayoutDashboard,
  IconInfoCircle,
  IconLayersIntersect,
  IconLink,
  IconList,
  IconLogout,
  IconMessage,
  IconMovie,
  IconMusic,
  IconPlayerPlay,
  IconPlus,
  IconRefresh,
  IconSearch,
  IconSettings,
  IconShieldCheck,
  IconSparkles,
  IconStar,
  IconSubtitles,
  IconTag,
  IconTrash,
  IconUpload,
  IconUser,
  IconUsers,
  IconX,
  IconDots,
  IconClipboardSearch,
  IconBolt,
  IconPencil,
  IconHome,
} from '@tabler/icons-vue'

const icons = {
  alert: IconAlertTriangle,
  arrowLeft: IconArrowLeft,
  arrowRight: IconArrowRight,
  calendar: IconCalendar,
  check: IconCheck,
  checkSquare: IconCheckbox,
  chevronDown: IconChevronDown,
  chevronLeft: IconChevronLeft,
  chevronRight: IconChevronRight,
  clock: IconClock,
  close: IconX,
  collection: IconFolders,
  copy: IconCopy,
  dashboard: IconLayoutDashboard,
  drive: IconFolder,
  edit: IconEdit,
  eye: IconEye,
  filter: IconFilter,
  film: IconMovie,
  folder: IconFolder,
  globe: IconGlobe,
  hash: IconHash,
  heart: IconHeart,
  history: IconHistory,
  info: IconInfoCircle,
  layers: IconLayersIntersect,
  link: IconLink,
  list: IconList,
  logout: IconLogout,
  message: IconMessage,
  monitor: IconDeviceDesktop,
  play: IconPlayerPlay,
  plus: IconPlus,
  refresh: IconRefresh,
  search: IconSearch,
  server: IconDeviceDesktop,
  settings: IconSettings,
  shield: IconShieldCheck,
  sparkles: IconSparkles,
  star: IconStar,
  subtitles: IconSubtitles,
  tag: IconTag,
  translate: IconLanguage,
  trash: IconTrash,
  upload: IconUpload,
  download: IconDownload,
  user: IconUser,
  users: IconUsers,
  wave: IconMusic,
  dots: IconDots,
  clipboardSearch: IconClipboardSearch,
  bolt: IconBolt,
  pencil: IconPencil,
  home: IconHome,
} as const

type IconName = keyof typeof icons

withDefaults(
  defineProps<{
    name: string
    size?: number
    filled?: boolean
    strokeWidth?: number
  }>(),
  {
    size: 16,
    filled: false,
    strokeWidth: 2,
  },
)

</script>

<style scoped lang="scss">
.icon {
  display: block;
  flex: 0 0 auto;
}
</style>
