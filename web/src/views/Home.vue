<template>
  <div class="home">
    <!-- Animated background -->
    <div class="bg-grid"></div>
    <div class="bg-particles">
      <div v-for="i in 6" :key="i" class="particle" :class="'p' + i"></div>
    </div>

    <!-- Header -->
    <header class="header">
      <div class="logo-section">
        <div class="logo-icon">
          <svg viewBox="0 0 48 48" fill="none">
            <path d="M24 4L4 14v20l20 10 20-10V14L24 4z" stroke="currentColor" stroke-width="2" fill="rgba(139,92,246,0.1)"/>
            <path d="M24 14l-10 5v10l10 5 10-5V19l-10-5z" stroke="currentColor" stroke-width="2" fill="rgba(139,92,246,0.2)"/>
            <circle cx="24" cy="24" r="4" fill="currentColor"/>
          </svg>
        </div>
        <div class="logo-text">
          <h1>赛博乱斗</h1>
          <span class="subtitle">CYBER BRAWL</span>
        </div>
      </div>
    </header>

    <!-- Quick Actions -->
    <div class="actions-row">
      <button class="action-btn primary" @click="$router.push('/awaken')">
        <span class="btn-icon">⚡</span>
        <span class="btn-text">觉醒卡牌</span>
      </button>
      <button class="action-btn secondary" @click="$router.push('/history')">
        <span class="btn-icon">📜</span>
        <span class="btn-text">战绩</span>
      </button>
    </div>

    <!-- Card Collection -->
    <section class="card-collection">
      <div class="section-header">
        <div class="section-title">
          <span class="title-accent"></span>
          <h2>我的战斗卡组</h2>
        </div>
        <span class="card-count">{{ cards.length }} 张</span>
      </div>

      <div v-if="loading" class="loading-state">
        <div class="loading-spinner">
          <div class="spinner-ring"></div>
          <div class="spinner-ring delay"></div>
        </div>
        <p>加载卡组中...</p>
      </div>

      <div v-else-if="cards.length === 0" class="empty-state">
        <div class="empty-icon">🃏</div>
        <p class="empty-title">卡组为空</p>
        <p class="empty-desc">拍下身边的物品，AI将赋予其战斗灵魂</p>
        <button class="action-btn primary small" @click="$router.push('/awaken')">
          <span class="btn-icon">⚡</span>
          <span class="btn-text">立即觉醒</span>
        </button>
      </div>

      <div v-else class="cards-grid">
        <CardItem
          v-for="card in cards"
          :key="card.id"
          :card="card"
          @select="goToBattle"
        />
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { listCards, type UserCard } from '../api'
import CardItem from '../components/CardItem.vue'

const router = useRouter()
const cards = ref<UserCard[]>([])
const loading = ref(true)

onMounted(async () => {
  try {
    const res = await listCards()
    cards.value = res.data.cards || []
  } finally {
    loading.value = false
  }
})

function goToBattle(card: UserCard) {
  router.push({ path: '/battle', query: { card_id: card.id } })
}
</script>

<style scoped>
.home {
  position: relative;
  padding: 20px 16px 40px;
  min-height: 100vh;
  overflow: hidden;
}

/* Animated grid background */
.bg-grid {
  position: fixed;
  inset: 0;
  background-image:
    linear-gradient(rgba(139, 92, 246, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(139, 92, 246, 0.03) 1px, transparent 1px);
  background-size: 40px 40px;
  pointer-events: none;
}

.bg-particles {
  position: fixed;
  inset: 0;
  pointer-events: none;
  overflow: hidden;
}

.particle {
  position: absolute;
  width: 3px;
  height: 3px;
  border-radius: 50%;
  background: var(--primary-light);
  opacity: 0.4;
  animation: float 8s infinite ease-in-out;
}
.p1 { top: 20%; left: 10%; animation-delay: 0s; }
.p2 { top: 60%; left: 80%; animation-delay: 1.5s; }
.p3 { top: 40%; left: 50%; animation-delay: 3s; }
.p4 { top: 80%; left: 20%; animation-delay: 4.5s; }
.p5 { top: 10%; left: 70%; animation-delay: 6s; }
.p6 { top: 50%; left: 30%; animation-delay: 7s; }

@keyframes float {
  0%, 100% { transform: translateY(0) scale(1); opacity: 0.4; }
  50% { transform: translateY(-30px) scale(1.5); opacity: 0.8; }
}

/* Header */
.header {
  position: relative;
  z-index: 1;
  margin-bottom: 24px;
}

.logo-section {
  display: flex;
  align-items: center;
  gap: 14px;
}

.logo-icon {
  width: 48px;
  height: 48px;
  color: var(--primary);
  animation: pulse-glow 3s infinite ease-in-out;
}

@keyframes pulse-glow {
  0%, 100% { filter: drop-shadow(0 0 4px rgba(139, 92, 246, 0.3)); }
  50% { filter: drop-shadow(0 0 12px rgba(139, 92, 246, 0.6)); }
}

.logo-text h1 {
  font-size: 26px;
  font-weight: 900;
  background: linear-gradient(135deg, #a78bfa, #f43f5e);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  letter-spacing: 2px;
}

.subtitle {
  font-family: 'Orbitron', monospace;
  font-size: 11px;
  font-weight: 600;
  color: var(--text-muted);
  letter-spacing: 4px;
}

/* Actions */
.actions-row {
  position: relative;
  z-index: 1;
  display: flex;
  gap: 12px;
  margin-bottom: 28px;
}

.action-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 20px;
  border: none;
  border-radius: 14px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  font-family: inherit;
}

.action-btn.primary {
  flex: 1;
  background: linear-gradient(135deg, #8b5cf6, #7c3aed);
  color: #fff;
  box-shadow: 0 4px 16px rgba(139, 92, 246, 0.3);
}

.action-btn.primary:active {
  transform: scale(0.96);
  box-shadow: 0 2px 8px rgba(139, 92, 246, 0.2);
}

.action-btn.secondary {
  background: var(--bg-panel);
  color: var(--text-dim);
  border: 1px solid var(--border-glow);
}

.action-btn.secondary:active {
  transform: scale(0.96);
  background: var(--bg-card);
}

.action-btn.small {
  padding: 10px 16px;
  font-size: 13px;
}

.btn-icon {
  font-size: 18px;
}

/* Card Collection */
.card-collection {
  position: relative;
  z-index: 1;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 10px;
}

.title-accent {
  width: 4px;
  height: 20px;
  background: linear-gradient(180deg, var(--primary), var(--accent));
  border-radius: 2px;
}

.section-title h2 {
  font-size: 18px;
  font-weight: 700;
  color: var(--text);
}

.card-count {
  font-family: 'Orbitron', monospace;
  font-size: 12px;
  color: var(--text-muted);
  background: var(--bg-panel);
  padding: 4px 10px;
  border-radius: 20px;
  border: 1px solid var(--border-glow);
}

/* Loading */
.loading-state {
  text-align: center;
  padding: 60px 0;
}

.loading-spinner {
  position: relative;
  width: 48px;
  height: 48px;
  margin: 0 auto 16px;
}

.spinner-ring {
  position: absolute;
  inset: 0;
  border: 2px solid transparent;
  border-top-color: var(--primary);
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

.spinner-ring.delay {
  inset: 6px;
  border-top-color: var(--accent);
  animation-direction: reverse;
  animation-duration: 0.8s;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-state p {
  color: var(--text-muted);
  font-size: 14px;
}

/* Empty state */
.empty-state {
  text-align: center;
  padding: 48px 20px;
  background: var(--bg-panel);
  border-radius: 20px;
  border: 1px dashed var(--border-glow);
}

.empty-icon {
  font-size: 56px;
  margin-bottom: 16px;
}

.empty-title {
  font-size: 18px;
  font-weight: 700;
  color: var(--text);
  margin-bottom: 8px;
}

.empty-desc {
  font-size: 14px;
  color: var(--text-muted);
  margin-bottom: 20px;
}

/* Cards grid */
.cards-grid {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
</style>
