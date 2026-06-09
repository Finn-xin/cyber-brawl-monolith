<template>
  <div class="detail-view">
    <div class="page-header">
      <button class="back-btn" @click="$router.back()">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M19 12H5M12 19l-7-7 7-7"/>
        </svg>
      </button>
      <div class="page-title">卡牌详情</div>
      <div class="header-spacer"></div>
    </div>

    <div v-if="loading" class="loading-state">
      <div class="loading-spinner"><div class="spinner-ring"></div></div>
    </div>

    <div v-else-if="detail" class="detail-content">
      <!-- Card hero section -->
      <div class="card-hero">
        <div class="hero-glow"></div>
        <div class="hero-inner">
          <div class="hero-avatar">
            <img v-if="detail.card.image_url" :src="detail.card.image_url" class="avatar-img" />
            <div v-else class="avatar-placeholder">{{ detail.card.card_name[0] }}</div>
          </div>
          <div class="hero-info">
            <h1 class="hero-name">{{ detail.card.card_name }}</h1>
            <div class="hero-meta">
              <div class="hero-score">
                <span class="score-icon">⭐</span>
                <span class="score-val">{{ detail.card.score }}</span>
                <span class="score-label">积分</span>
              </div>
              <div v-if="detail.card.element" class="hero-element" :style="{ color: getElementInfo(detail.card.element)?.color, borderColor: getElementInfo(detail.card.element)?.color + '60' }">
                {{ getElementInfo(detail.card.element)?.icon }} {{ getElementInfo(detail.card.element)?.name }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Battle Stats -->
      <div class="stats-panel">
        <div class="panel-header">
          <span class="panel-icon">📊</span>
          <span class="panel-label">战斗数据</span>
        </div>
        <div class="stats-grid">
          <div class="stat-item">
            <span class="stat-value">{{ detail.battle_stats.total_battles }}</span>
            <span class="stat-name">总场次</span>
          </div>
          <div class="stat-item win">
            <span class="stat-value">{{ detail.battle_stats.wins }}</span>
            <span class="stat-name">胜利</span>
          </div>
          <div class="stat-item lose">
            <span class="stat-value">{{ detail.battle_stats.losses }}</span>
            <span class="stat-name">失败</span>
          </div>
          <div class="stat-item rate">
            <span class="stat-value">{{ detail.battle_stats.win_rate }}%</span>
            <span class="stat-name">胜率</span>
          </div>
        </div>
      </div>

      <!-- Persona -->
      <div class="info-panel">
        <div class="panel-header">
          <span class="panel-icon">🎭</span>
          <span class="panel-label">角色人设</span>
        </div>
        <p class="persona-text">{{ detail.card.persona }}</p>
      </div>

      <!-- Attack Skills -->
      <div class="info-panel">
        <div class="panel-header">
          <span class="panel-icon">⚔️</span>
          <span class="panel-label">攻击技能</span>
        </div>
        <div class="skills-list">
          <div v-for="skill in detail.card.skills" :key="skill.name" class="skill-item attack">
            <div class="skill-header">
              <span class="skill-name">{{ skill.name }}</span>
              <span class="skill-stats">
                <span v-if="skill.element" class="skill-element" :style="{ color: getElementInfo(skill.element)?.color }">{{ getElementInfo(skill.element)?.icon }}</span>
                <span v-if="skill.power" class="skill-power">{{ skill.power }}</span>
              </span>
            </div>
            <span class="skill-desc">{{ skill.description }}</span>
          </div>
        </div>
      </div>

      <!-- Defense Skills -->
      <div v-if="detail.card.defense_skills?.length" class="info-panel">
        <div class="panel-header">
          <span class="panel-icon">🛡️</span>
          <span class="panel-label">防御技能</span>
        </div>
        <div class="skills-list">
          <div v-for="skill in detail.card.defense_skills" :key="skill.name" class="skill-item defense">
            <div class="skill-header">
              <span class="skill-name">{{ skill.name }}</span>
              <span class="skill-stats">
                <span v-if="skill.element" class="skill-element" :style="{ color: getElementInfo(skill.element)?.color }">{{ getElementInfo(skill.element)?.icon }}</span>
                <span v-if="skill.power" class="skill-power defense-power">{{ skill.power }}</span>
              </span>
            </div>
            <span class="skill-desc">{{ skill.description }}</span>
          </div>
        </div>
      </div>

      <!-- Trash talk style -->
      <div class="info-panel">
        <div class="panel-header">
          <span class="panel-icon">💬</span>
          <span class="panel-label">垃圾话风格</span>
        </div>
        <div class="style-text">{{ detail.card.trash_talk_style }}</div>
      </div>

      <!-- Action -->
      <button class="battle-btn" @click="goToBattle">
        <span>⚔️</span> 出战
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getCardDetail, type CardDetail } from '../api'
import { getElementInfo } from '../game/elements'

const route = useRoute()
const router = useRouter()
const loading = ref(true)
const detail = ref<CardDetail | null>(null)

onMounted(async () => {
  const cardId = route.query.id as string
  if (!cardId) {
    router.back()
    return
  }
  try {
    const res = await getCardDetail(cardId)
    if (res.code === 0) {
      detail.value = res.data
    }
  } finally {
    loading.value = false
  }
})

function goToBattle() {
  if (detail.value) {
    router.push({ path: '/battle', query: { card_id: detail.value.card.id } })
  }
}
</script>

<style scoped>
.detail-view {
  min-height: 100vh;
  background: var(--bg-deep);
  padding: 0 16px 24px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 0;
}

.back-btn {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-panel);
  border: 1px solid var(--border-glow);
  border-radius: 10px;
  color: var(--primary-light);
  cursor: pointer;
}

.back-btn svg { width: 18px; height: 18px; }

.page-title {
  font-size: 18px;
  font-weight: 700;
  color: var(--text);
}

.header-spacer { width: 36px; }

/* Loading */
.loading-state {
  display: flex;
  justify-content: center;
  padding: 60px 0;
}

.loading-spinner {
  width: 40px;
  height: 40px;
}

.spinner-ring {
  width: 100%;
  height: 100%;
  border: 2px solid transparent;
  border-top-color: var(--primary);
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin { to { transform: rotate(360deg); } }

/* Hero */
.card-hero {
  position: relative;
  border-radius: 20px;
  overflow: hidden;
  margin-bottom: 16px;
}

.hero-glow {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, rgba(139, 92, 246, 0.2), rgba(244, 63, 94, 0.1));
  border: 1px solid rgba(139, 92, 246, 0.25);
  border-radius: 20px;
}

.hero-inner {
  position: relative;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 24px 20px;
}

.hero-avatar {
  flex-shrink: 0;
}

.avatar-img {
  width: 80px;
  height: 80px;
  border-radius: 14px;
  object-fit: cover;
  border: 2px solid rgba(139, 92, 246, 0.4);
}

.avatar-placeholder {
  width: 80px;
  height: 80px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #7c3aed, #ec4899);
  font-size: 32px;
  font-weight: 900;
  color: #fff;
}

.hero-name {
  font-size: 22px;
  font-weight: 900;
  color: #fff;
  margin-bottom: 8px;
}

.hero-score {
  display: flex;
  align-items: center;
  gap: 4px;
}

.score-icon { font-size: 14px; }
.score-val {
  font-family: 'Orbitron', monospace;
  font-size: 18px;
  font-weight: 700;
  color: var(--gold);
}
.score-label {
  font-size: 12px;
  color: var(--text-muted);
  margin-left: 4px;
}

.hero-meta {
  display: flex;
  align-items: center;
  gap: 12px;
}

.hero-element {
  font-size: 13px;
  font-weight: 700;
  padding: 3px 10px;
  border: 1.5px solid;
  border-radius: 20px;
  background: rgba(0, 0, 0, 0.2);
}

/* Stats */
.stats-panel {
  background: var(--bg-panel);
  border-radius: 14px;
  border: 1px solid rgba(139, 92, 246, 0.1);
  padding: 16px;
  margin-bottom: 12px;
}

.panel-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.panel-icon { font-size: 16px; }

.panel-label {
  font-size: 13px;
  font-weight: 700;
  color: var(--text-dim);
  text-transform: uppercase;
  letter-spacing: 1px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
}

.stat-item {
  text-align: center;
  padding: 10px 4px;
  background: rgba(139, 92, 246, 0.06);
  border-radius: 10px;
}

.stat-value {
  display: block;
  font-family: 'Orbitron', monospace;
  font-size: 16px;
  font-weight: 700;
  color: var(--text);
  margin-bottom: 2px;
}

.stat-item.win .stat-value { color: var(--green-light); }
.stat-item.lose .stat-value { color: var(--accent); }
.stat-item.rate .stat-value { color: var(--gold); }

.stat-name {
  font-size: 10px;
  color: var(--text-muted);
}

/* Info panels */
.info-panel {
  background: var(--bg-panel);
  border-radius: 14px;
  border: 1px solid rgba(139, 92, 246, 0.1);
  padding: 16px;
  margin-bottom: 12px;
}

.persona-text {
  font-size: 14px;
  color: var(--text-dim);
  line-height: 1.6;
}

.skills-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.skill-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 8px 12px;
  border-radius: 8px;
}

.skill-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.skill-stats {
  display: flex;
  align-items: center;
  gap: 6px;
}

.skill-element {
  font-size: 14px;
}

.skill-power {
  font-family: 'Orbitron', monospace;
  font-size: 13px;
  font-weight: 700;
  color: var(--accent);
  background: rgba(244, 63, 94, 0.1);
  padding: 2px 8px;
  border-radius: 6px;
}

.skill-power.defense-power {
  color: var(--cyan-light);
  background: rgba(6, 182, 212, 0.1);
}

.skill-item.attack {
  background: rgba(244, 63, 94, 0.06);
  border-left: 2px solid var(--accent);
}

.skill-item.defense {
  background: rgba(6, 182, 212, 0.06);
  border-left: 2px solid var(--cyan);
}

.skill-name {
  font-size: 14px;
  font-weight: 600;
}

.skill-item.attack .skill-name { color: var(--accent); }
.skill-item.defense .skill-name { color: var(--cyan-light); }

.skill-desc {
  font-size: 12px;
  color: var(--text-muted);
}

.style-text {
  font-size: 14px;
  color: var(--gold);
  font-style: italic;
  padding: 8px 12px;
  background: rgba(251, 191, 36, 0.06);
  border-radius: 8px;
  border-left: 2px solid var(--gold);
}

/* Battle button */
.battle-btn {
  width: 100%;
  margin-top: 8px;
  padding: 16px;
  border: none;
  border-radius: 14px;
  font-size: 16px;
  font-weight: 700;
  cursor: pointer;
  font-family: inherit;
  background: linear-gradient(135deg, #f43f5e, #e11d48);
  color: #fff;
  box-shadow: 0 4px 20px rgba(244, 63, 94, 0.3);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  transition: transform 0.2s;
}

.battle-btn:active {
  transform: scale(0.97);
}
</style>
