<template>
  <div class="game-card" @click="goToDetail">
    <!-- Card frame glow -->
    <div class="card-glow"></div>

    <div class="card-inner">
      <!-- Card image / avatar -->
      <div class="card-avatar">
        <img v-if="card.image_url" :src="card.image_url" class="avatar-img" />
        <div v-else class="avatar-placeholder">
          <span>{{ card.card_name[0] }}</span>
        </div>
        <div class="score-badge">
          <span class="score-icon">⭐</span>
          <span class="score-val">{{ card.score }}</span>
        </div>
      </div>

      <!-- Card info -->
      <div class="card-body">
        <div class="card-name">{{ card.card_name }}</div>
        <div class="card-persona">{{ card.persona }}</div>
        <div class="card-skills">
          <span
            v-for="skill in displaySkills"
            :key="skill.name"
            class="skill-tag"
          >{{ skill.name }}</span>
        </div>
      </div>

      <!-- Battle button -->
      <div class="card-action" @click.stop="$emit('select', card)">
        <div class="battle-icon">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/>
          </svg>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import type { UserCard } from '../api'

const props = defineProps<{ card: UserCard }>()
defineEmits<{ select: [card: UserCard] }>()

const router = useRouter()

const displaySkills = computed(() => {
  return (props.card.skills || []).slice(0, 3)
})

function goToDetail() {
  router.push({ path: '/card-detail', query: { id: props.card.id } })
}
</script>

<style scoped>
.game-card {
  position: relative;
  border-radius: 16px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.game-card:active {
  transform: scale(0.97);
}

.card-glow {
  position: absolute;
  inset: -1px;
  border-radius: 17px;
  background: linear-gradient(135deg, rgba(139, 92, 246, 0.4), rgba(244, 63, 94, 0.2), rgba(6, 182, 212, 0.3));
  opacity: 0.6;
  transition: opacity 0.3s;
}

.game-card:active .card-glow {
  opacity: 1;
}

.card-inner {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px;
  background: linear-gradient(135deg, var(--bg-card), var(--bg-panel));
  border-radius: 16px;
  border: 1px solid rgba(139, 92, 246, 0.15);
}

/* Avatar */
.card-avatar {
  position: relative;
  flex-shrink: 0;
}

.avatar-img {
  width: 64px;
  height: 64px;
  border-radius: 12px;
  object-fit: cover;
  border: 2px solid rgba(139, 92, 246, 0.3);
}

.avatar-placeholder {
  width: 64px;
  height: 64px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #7c3aed, #ec4899);
  font-size: 26px;
  font-weight: 900;
  color: #fff;
  border: 2px solid rgba(139, 92, 246, 0.3);
}

.score-badge {
  position: absolute;
  bottom: -4px;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  align-items: center;
  gap: 2px;
  background: var(--bg-deep);
  border: 1px solid rgba(251, 191, 36, 0.4);
  border-radius: 10px;
  padding: 2px 8px;
  white-space: nowrap;
}

.score-icon {
  font-size: 10px;
}

.score-val {
  font-family: 'Orbitron', monospace;
  font-size: 11px;
  font-weight: 600;
  color: var(--gold);
}

/* Body */
.card-body {
  flex: 1;
  min-width: 0;
}

.card-name {
  font-size: 16px;
  font-weight: 700;
  color: #fff;
  margin-bottom: 4px;
}

.card-persona {
  font-size: 12px;
  color: var(--text-muted);
  margin-bottom: 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-skills {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.skill-tag {
  font-size: 10px;
  padding: 2px 8px;
  background: rgba(139, 92, 246, 0.15);
  border: 1px solid rgba(139, 92, 246, 0.25);
  border-radius: 6px;
  color: var(--primary-light);
  white-space: nowrap;
}

/* Action */
.card-action {
  flex-shrink: 0;
}

.battle-icon {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(244, 63, 94, 0.1);
  border: 1px solid rgba(244, 63, 94, 0.3);
  border-radius: 10px;
  color: var(--accent);
  transition: all 0.3s;
}

.battle-icon svg {
  width: 18px;
  height: 18px;
}

.game-card:active .battle-icon {
  background: rgba(244, 63, 94, 0.2);
  border-color: rgba(244, 63, 94, 0.5);
}
</style>
