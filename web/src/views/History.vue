<template>
  <div class="history-view">
    <!-- Header -->
    <div class="page-header">
      <button class="back-btn" @click="$router.back()">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M19 12H5M12 19l-7-7 7-7"/>
        </svg>
      </button>
      <div class="page-title">战绩档案</div>
      <div class="record-count">
        <span class="count-num">{{ records.length }}</span>
        <span class="count-label">场</span>
      </div>
    </div>

    <!-- Records list -->
    <div class="records-container">
      <div v-if="loading" class="loading-state">
        <div class="loading-spinner">
          <div class="spinner-ring"></div>
          <div class="spinner-ring delay"></div>
        </div>
        <p>加载战绩中...</p>
      </div>

      <div v-else-if="records.length === 0" class="empty-state">
        <div class="empty-icon">⚔️</div>
        <p class="empty-title">尚无战绩</p>
        <p class="empty-desc">去发起一场对战吧</p>
      </div>

      <div v-else class="records-list">
        <div
          v-for="record in records"
          :key="record.id"
          class="record-card"
          :class="record.is_win ? 'win' : 'lose'"
          @click="openReplay(record)"
        >
          <div class="record-result">
            <div class="result-indicator" :class="record.is_win ? 'win' : 'lose'">
              {{ record.is_win ? 'W' : 'L' }}
            </div>
          </div>

          <div class="record-body">
            <div class="matchup-line">
              <span class="card-name mine">{{ record.attacker_card_name }}</span>
              <span class="matchup-vs">vs</span>
              <span class="card-name enemy">{{ record.defender_card_name }}</span>
            </div>
            <div class="record-meta">
              <span v-if="record.easter_egg" class="egg-badge">🎊 {{ record.easter_egg.title }}</span>
              <span class="meta-time">{{ record.created_at }}</span>
            </div>
          </div>

          <div class="record-score">
            <span class="score-val" :class="record.score_change > 0 ? 'positive' : 'negative'">
              {{ record.score_change > 0 ? '+' : '' }}{{ record.score_change }}
            </span>
            <span class="replay-cta">回放 ▶</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Replay overlay -->
    <transition name="replay-slide">
      <div v-if="showReplay" class="replay-overlay" @click="closeReplay">
        <div class="replay-panel" @click.stop>
          <!-- Replay header -->
          <div class="replay-header">
            <div class="replay-title">对战回放</div>
            <button class="close-btn" @click="closeReplay">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M18 6L6 18M6 6l12 12"/>
              </svg>
            </button>
          </div>

          <div v-if="replayRecord" class="replay-body">
            <!-- Fighters -->
            <div class="replay-fighters">
              <div class="replay-fighter mine">
                <div class="rf-badge">我方</div>
                <div class="rf-name">{{ replayRecord.attacker_card_name }}</div>
                <HpBar :current="replayHpA" :max="100" />
              </div>
              <div class="replay-vs">
                <div class="vs-diamond"><span>VS</span></div>
              </div>
              <div class="replay-fighter enemy">
                <div class="rf-badge">对手</div>
                <div class="rf-name">{{ replayRecord.defender_card_name }}</div>
                <HpBar :current="replayHpB" :max="100" />
              </div>
            </div>

            <!-- Rounds -->
            <div class="replay-rounds">
              <BattleRound
                v-for="(report, idx) in replayRecord.reports"
                :key="idx"
                :report="report"
                :phase="idx < replayRound ? 4 : 0"
              />
            </div>

            <!-- Result -->
            <transition name="fade">
              <div v-if="replayDone" class="replay-result">
                <div class="replay-result-badge" :class="replayRecord.is_win ? 'win' : 'lose'">
                  <span class="rr-icon">{{ replayRecord.is_win ? '🏆' : '💀' }}</span>
                  <span class="rr-text">{{ replayRecord.is_win ? '胜利' : '战败' }}</span>
                </div>
              </div>
            </transition>

            <!-- Controls -->
            <div class="replay-controls">
              <button
                v-if="!replayPlaying && !replayDone"
                class="ctrl-btn primary"
                @click="startReplay"
              >
                <span>▶</span> 播放回放
              </button>
              <button
                v-if="replayDone"
                class="ctrl-btn secondary"
                @click="resetReplay"
              >
                <span>↺</span> 重新播放
              </button>
              <div v-if="replayPlaying" class="playing-indicator">
                <div class="play-dot"></div>
                <span>回放中...</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getBattleHistory, type RoundReport, type EasterEgg } from '../api'
import BattleRound from '../components/BattleRound.vue'
import HpBar from '../components/HpBar.vue'

interface HistoryRecord {
  id: string
  attacker_card_name: string
  defender_card_name: string
  attacker_card_id: string
  defender_card_id: string
  winner_card_id: string
  reports: RoundReport[]
  score_change: number
  is_win: boolean
  easter_egg?: EasterEgg
  created_at: string
}

const loading = ref(true)
const records = ref<HistoryRecord[]>([])

// Replay state
const showReplay = ref(false)
const replayRecord = ref<HistoryRecord | null>(null)
const replayRound = ref(0)
const replayHpA = ref(100)
const replayHpB = ref(100)
const replayPlaying = ref(false)
const replayDone = ref(false)
let replayTimer: number | null = null

onMounted(async () => {
  try {
    const res = await getBattleHistory()
    records.value = res.data?.records || []
  } finally {
    loading.value = false
  }
})

function openReplay(record: HistoryRecord) {
  replayRecord.value = record
  showReplay.value = true
  resetReplay()
}

function closeReplay() {
  showReplay.value = false
  stopReplayTimer()
}

function resetReplay() {
  stopReplayTimer()
  replayRound.value = 0
  replayHpA.value = 100
  replayHpB.value = 100
  replayPlaying.value = false
  replayDone.value = false
}

function startReplay() {
  if (!replayRecord.value) return
  replayPlaying.value = true
  const reports = replayRecord.value.reports
  let round = 0

  replayTimer = window.setInterval(() => {
    if (round >= reports.length) {
      stopReplayTimer()
      replayPlaying.value = false
      replayDone.value = true
      return
    }

    replayRound.value = round + 1
    const report = reports[round]
    const dmg = report.final_damage || report.damage

    if (report.attacker === replayRecord.value!.attacker_card_name) {
      replayHpB.value = Math.max(0, replayHpB.value - dmg)
    } else {
      replayHpA.value = Math.max(0, replayHpA.value - dmg)
    }

    round++
  }, 2000)
}

function stopReplayTimer() {
  if (replayTimer) {
    clearInterval(replayTimer)
    replayTimer = null
  }
}
</script>

<style scoped>
.history-view {
  min-height: 100vh;
  background: var(--bg-deep);
  padding: 0 16px 24px;
}

/* Header */
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 0;
  position: sticky;
  top: 0;
  background: var(--bg-deep);
  z-index: 10;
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

.back-btn svg {
  width: 18px;
  height: 18px;
}

.page-title {
  font-size: 18px;
  font-weight: 700;
  color: var(--text);
}

.record-count {
  display: flex;
  align-items: baseline;
  gap: 2px;
  background: var(--bg-panel);
  border: 1px solid var(--border-glow);
  border-radius: 10px;
  padding: 4px 12px;
}

.count-num {
  font-family: 'Orbitron', monospace;
  font-size: 14px;
  font-weight: 700;
  color: var(--primary-light);
}

.count-label {
  font-size: 11px;
  color: var(--text-muted);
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

/* Empty */
.empty-state {
  text-align: center;
  padding: 60px 20px;
}

.empty-icon {
  font-size: 48px;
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
}

/* Records */
.records-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.record-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px;
  background: var(--bg-panel);
  border-radius: 14px;
  border: 1px solid rgba(139, 92, 246, 0.08);
  cursor: pointer;
  transition: all 0.2s;
}

.record-card:active {
  transform: scale(0.98);
}

.record-card.win {
  border-left: 3px solid var(--green);
}

.record-card.lose {
  border-left: 3px solid var(--accent);
}

/* Result indicator */
.result-indicator {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  font-family: 'Orbitron', monospace;
  font-size: 13px;
  font-weight: 800;
}

.result-indicator.win {
  background: rgba(16, 185, 129, 0.15);
  color: var(--green-light);
  border: 1px solid rgba(16, 185, 129, 0.3);
}

.result-indicator.lose {
  background: rgba(244, 63, 94, 0.15);
  color: var(--accent);
  border: 1px solid rgba(244, 63, 94, 0.3);
}

/* Record body */
.record-body {
  flex: 1;
  min-width: 0;
}

.matchup-line {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
}

.card-name {
  font-size: 14px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.card-name.mine { color: var(--cyan-light); }
.card-name.enemy { color: var(--accent); }

.matchup-vs {
  font-size: 10px;
  color: var(--text-muted);
  flex-shrink: 0;
}

.record-meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.egg-badge {
  font-size: 10px;
  padding: 1px 6px;
  background: rgba(251, 191, 36, 0.1);
  border: 1px solid rgba(251, 191, 36, 0.3);
  border-radius: 6px;
  color: var(--gold);
  white-space: nowrap;
}

.meta-time {
  font-size: 11px;
  color: var(--text-muted);
}

/* Score */
.record-score {
  text-align: right;
  flex-shrink: 0;
}

.score-val {
  display: block;
  font-family: 'Orbitron', monospace;
  font-size: 14px;
  font-weight: 700;
  margin-bottom: 2px;
}

.score-val.positive { color: var(--gold); }
.score-val.negative { color: var(--accent); }

.replay-cta {
  font-size: 10px;
  color: var(--primary-light);
}

/* ============= REPLAY ============= */
.replay-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.9);
  z-index: 100;
  display: flex;
  align-items: flex-end;
  justify-content: center;
}

.replay-panel {
  width: 100%;
  max-height: 90vh;
  background: var(--bg-deep);
  border-radius: 24px 24px 0 0;
  border: 1px solid var(--border-glow);
  border-bottom: none;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.replay-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 20px 16px;
  border-bottom: 1px solid rgba(139, 92, 246, 0.1);
  position: sticky;
  top: 0;
  background: var(--bg-deep);
  z-index: 1;
}

.replay-title {
  font-size: 18px;
  font-weight: 700;
  color: var(--text);
}

.close-btn {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-panel);
  border: 1px solid var(--border-glow);
  border-radius: 8px;
  color: var(--text-muted);
  cursor: pointer;
}

.close-btn svg {
  width: 16px;
  height: 16px;
}

.replay-body {
  padding: 20px;
  flex: 1;
  overflow-y: auto;
}

/* Replay fighters */
.replay-fighters {
  display: flex;
  align-items: stretch;
  gap: 10px;
  margin-bottom: 20px;
  padding: 14px;
  background: var(--bg-panel);
  border-radius: 14px;
  border: 1px solid rgba(139, 92, 246, 0.1);
}

.replay-fighter {
  flex: 1;
}

.rf-badge {
  font-size: 10px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 1px;
  margin-bottom: 4px;
}

.replay-fighter.mine .rf-badge { color: var(--cyan); }
.replay-fighter.enemy .rf-badge { color: var(--accent); }

.rf-name {
  font-size: 14px;
  font-weight: 700;
  color: #fff;
  margin-bottom: 8px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.replay-vs {
  display: flex;
  align-items: center;
  padding: 0 4px;
}

.vs-diamond {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-deep);
  border: 1px solid var(--border-glow);
  border-radius: 6px;
  transform: rotate(45deg);
}

.vs-diamond span {
  transform: rotate(-45deg);
  font-family: 'Orbitron', monospace;
  font-size: 8px;
  font-weight: 800;
  color: var(--accent);
}

/* Replay rounds */
.replay-rounds {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 20px;
}

/* Replay result */
.replay-result {
  text-align: center;
  margin: 16px 0;
}

.replay-result-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 24px;
  border-radius: 12px;
}

.replay-result-badge.win {
  background: rgba(16, 185, 129, 0.15);
  border: 1px solid rgba(16, 185, 129, 0.3);
}

.replay-result-badge.lose {
  background: rgba(244, 63, 94, 0.15);
  border: 1px solid rgba(244, 63, 94, 0.3);
}

.rr-icon {
  font-size: 20px;
}

.rr-text {
  font-size: 18px;
  font-weight: 700;
}

.replay-result-badge.win .rr-text { color: var(--green-light); }
.replay-result-badge.lose .rr-text { color: var(--accent); }

/* Controls */
.replay-controls {
  text-align: center;
  padding: 12px 0;
}

.ctrl-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 24px;
  border: none;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  font-family: inherit;
  transition: transform 0.2s;
}

.ctrl-btn:active {
  transform: scale(0.96);
}

.ctrl-btn.primary {
  background: linear-gradient(135deg, #8b5cf6, #7c3aed);
  color: #fff;
  box-shadow: 0 4px 12px rgba(139, 92, 246, 0.3);
}

.ctrl-btn.secondary {
  background: var(--bg-panel);
  color: var(--text-dim);
  border: 1px solid var(--border-glow);
}

.playing-indicator {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--primary-light);
  font-size: 14px;
}

.play-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--primary);
  animation: dot-pulse 1s infinite;
}

@keyframes dot-pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.4; transform: scale(0.7); }
}

/* Transitions */
.replay-slide-enter-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.replay-slide-leave-active {
  transition: all 0.2s ease;
}
.replay-slide-enter-from {
  opacity: 0;
}
.replay-slide-enter-from .replay-panel {
  transform: translateY(100%);
}
.replay-slide-leave-to {
  opacity: 0;
}

.fade-enter-active { transition: opacity 0.4s ease; }
.fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
