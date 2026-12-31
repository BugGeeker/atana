<template>
  <RouterLink
    class="cast-item"
    :class="`cast-item-${size}`"
    :to="{ name: 'actor-detail', params: { id: actor.actor_id } }"
  >
    <span class="cast-avatar">
      <img v-if="actor.avatar" :src="mediaUrl(actor.avatar)" alt="" referrerpolicy="no-referrer" />
      <template v-else>{{ avatarInitial(actor.name_cn || actor.name_original) }}</template>
    </span>
    <b class="cast-name">{{ actor.name_cn || actor.name_original }}</b>
    <span class="cast-role" :title="roleLabel">{{ roleLabel }}</span>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { ActorLink } from '../types'
import { avatarInitial, mediaUrl } from '../utils/format'

const props = withDefaults(defineProps<{ actor: ActorLink; size?: 'large' | 'small' }>(), {
  size: 'large',
})
const roleLabel = computed(() =>
  props.actor.character ? `饰 ${props.actor.character}` : props.actor.job || '演员',
)
</script>

<style scoped lang="scss">
.cast-item {
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-items: center;
  color: inherit;
  text-align: center;
  text-decoration: none;
  &:hover .cast-name {
    color: var(--accent);
  }
}
.cast-avatar {
  display: grid;
  flex: 0 0 auto;
  place-items: center;
  overflow: hidden;
  border-radius: 50%;
  background: var(--chip);
  color: var(--muted);
  font-weight: 700;
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}
.cast-name,
.cast-role {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cast-name {
  font-weight: 600;
}
.cast-role {
  color: var(--muted);
}
.cast-item-large {
  .cast-avatar {
    width: 100px;
    height: 100px;
    font-size: 1.5rem;
  }
  .cast-name {
    margin-top: 12px;
    font-size: var(--text-base);
  }
  .cast-role {
    margin-top: 4px;
    font-size: var(--text-xs);
  }
}
.cast-item-small {
  gap: 4px;
  .cast-avatar {
    width: 56px;
    height: 56px;
  }
  .cast-name {
    font-size: var(--text-xs);
  }
  .cast-role {
    font-size: var(--text-2xs);
  }
}
</style>
