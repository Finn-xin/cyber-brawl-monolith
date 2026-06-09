<template>
  <div class="battle-view" ref="battleViewRef">
    <!-- Matching phase -->
    <div v-if="phase === 'matching'" class="matching-phase">
      <button class="mute-btn match-mute" @click="toggleMute">
        {{ soundMuted ? '🔇' : '🔊' }}
      </button>
      <div class="match-bg-effect"></div>

      <div class="match-arena">
        <div class="fighter-slot left">
          <div class="slot-frame">
            <div class="slot-icon">⚔️</div>
          </div>
          <div class="slot-label">我方</div>
        </div>

        <div class="match-center">
          <div class="energy-ring">
            <div class="ring r1"></div>
            <div class="ring r2"></div>
            <div class="ring r3"></div>
          </div>
          <div class="vs-text">VS</div>
        </div>

        <div class="fighter-slot right">
          <div class="slot-frame scanning">
            <div class="slot-icon">❓</div>
          </div>
          <div class="slot-label">匹配中</div>
        </div>
      </div>

      <div class="match-status">
        <div class="status-text">{{ matchingText }}</div>
        <div class="status-bar">
          <div class="status-fill"></div>
        </div>
        <div class="status-hint">正在全服匹配积分相近的对手...</div>
      </div>
    </div>

    <!-- Clash Intro -->
    <div v-else-if="phase === 'intro'" class="intro-phase">
      <div class="intro-bg"></div>
      <div class="intro-fighters">
        <div class="intro-card left" ref="introLeftRef">
          <img v-if="battleData!.my_card.image_url" :src="battleData!.my_card.image_url" />
          <div v-else class="intro-placeholder">{{ battleData!.my_card.name[0] }}</div>
          <div class="intro-name">{{ battleData!.my_card.name }}</div>
          <div class="intro-score">⭐ {{ battleData!.my_card.score }}</div>
          <div class="intro-element" v-if="battleData!.my_card.element" :style="{ color: getElementInfo(battleData!.my_card.element)?.color }">
            {{ getElementInfo(battleData!.my_card.element)?.icon }} {{ getElementInfo(battleData!.my_card.element)?.name }}
          </div>
        </div>

        <div class="intro-clash" ref="introClashRef">
          <div class="clash-text">VS</div>
          <div class="clash-spark"></div>
          <div v-if="introAdvantage !== 'neutral'" class="intro-advantage">
            <span v-if="introAdvantage === 'advantage'" class="adv-text win">
              {{ getElementInfo(battleData!.my_card.element)?.icon }} → {{ getElementInfo(battleData!.opponent_card.element)?.icon }} 属性克制！
            </span>
            <span v-else class="adv-text lose">
              {{ getElementInfo(battleData!.opponent_card.element)?.icon }} → {{ getElementInfo(battleData!.my_card.element)?.icon }} 属性劣势...
            </span>
          </div>
        </div>

        <div class="intro-card right" ref="introRightRef">
          <img v-if="battleData!.opponent_card.image_url" :src="battleData!.opponent_card.image_url" />
          <div v-else class="intro-placeholder">{{ battleData!.opponent_card.name[0] }}</div>
          <div class="intro-name">{{ battleData!.opponent_card.name }}</div>
          <div class="intro-score">⭐ {{ battleData!.opponent_card.score }}</div>
          <div class="intro-element" v-if="battleData!.opponent_card.element" :style="{ color: getElementInfo(battleData!.opponent_card.element)?.color }">
            {{ getElementInfo(battleData!.opponent_card.element)?.icon }} {{ getElementInfo(battleData!.opponent_card.element)?.name }}
          </div>
        </div>
      </div>
      <div class="intro-title" ref="introTitleRef">BATTLE START</div>
    </div>

    <!-- Battle Stage -->
    <div v-else-if="phase === 'battle'" class="stage-phase">
      <!-- Header -->
      <div class="arena-header">
        <button class="back-btn" @click="$router.push('/')">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M19 12H5M12 19l-7-7 7-7"/>
          </svg>
        </button>
        <div class="arena-title">实时对战</div>
        <div class="header-right">
          <button class="mute-btn" @click="toggleMute">
            {{ soundMuted ? '🔇' : '🔊' }}
          </button>
          <div class="round-indicator">
            <span class="round-label">ROUND</span>
            <span class="round-current">{{ currentRound }}</span>
          </div>
        </div>
      </div>

      <!-- Battle Stage: Two cards facing each other -->
      <div class="battle-stage">
        <div class="stage-fighter mine" ref="myFighterRef">
          <div class="stage-card-frame">
            <img v-if="battleData!.my_card.image_url" :src="battleData!.my_card.image_url" class="stage-img" />
            <div v-else class="stage-placeholder">{{ battleData!.my_card.name[0] }}</div>
          </div>
          <div class="stage-name">{{ battleData!.my_card.name }}</div>
          <div class="stage-element" v-if="battleData!.my_card.element" :style="{ borderColor: getElementInfo(battleData!.my_card.element)?.color + '80' }">
            {{ getElementInfo(battleData!.my_card.element)?.icon }}
          </div>
          <HpBar :current="myHp" :max="100" />
        </div>

        <!-- Center action area -->
        <div class="stage-center" ref="stageCenterRef">
          <div class="action-display" v-if="currentAction">
            <div class="action-skill">{{ currentAction }}</div>
          </div>
          <div class="vs-badge" v-else>VS</div>
        </div>

        <div class="stage-fighter enemy" ref="enemyFighterRef">
          <div class="stage-card-frame">
            <img v-if="battleData!.opponent_card.image_url" :src="battleData!.opponent_card.image_url" class="stage-img" />
            <div v-else class="stage-placeholder">{{ battleData!.opponent_card.name[0] }}</div>
          </div>
          <div class="stage-name">{{ battleData!.opponent_card.name }}</div>
          <div class="stage-element" v-if="battleData!.opponent_card.element" :style="{ borderColor: getElementInfo(battleData!.opponent_card.element)?.color + '80' }">
            {{ getElementInfo(battleData!.opponent_card.element)?.icon }}
          </div>
          <HpBar :current="opponentHp" :max="100" />
        </div>
      </div>

      <!-- Battle rounds (persistent, real-time reveal) -->
      <div class="battle-rounds" ref="battleRoundsRef">
        <BattleRound
          v-for="(report, idx) in battleData!.reports"
          :key="idx"
          :report="report"
          :phase="roundPhases[idx] || 0"
        />
      </div>

      <!-- Finishing blow overlay -->
      <transition name="finish-fade">
        <div v-if="showFinisher" class="finisher-overlay">
          <div class="finisher-spotlight"></div>
          <div class="finisher-text">FINAL BLOW</div>
          <div class="finisher-damage">-{{ finisherDamage }}</div>
        </div>
      </transition>
    </div>

    <!-- Result overlay -->
    <transition name="result-pop">
      <div v-if="showResult" class="result-overlay">
        <div class="result-card" :class="isWin ? 'victory' : 'defeat'" ref="resultCardRef">
          <button class="result-close" @click="showResult = false">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M18 6L6 18M6 6l12 12"/>
            </svg>
          </button>
          <div class="result-icon">{{ isWin ? '🏆' : '💀' }}</div>
          <div class="result-title">{{ isWin ? '胜利' : '战败' }}</div>
          <div class="result-subtitle">{{ isWin ? 'VICTORY' : 'DEFEAT' }}</div>
          <div class="score-change" :class="battleData!.score_change > 0 ? 'positive' : 'negative'">
            积分 {{ battleData!.score_change > 0 ? '+' : '' }}{{ battleData!.score_change }}
          </div>
          <!-- Easter egg -->
          <div v-if="battleData!.easter_egg" class="easter-egg-card">
            <div class="egg-header">
              <span class="egg-icon">🎊</span>
              <span class="egg-title">{{ battleData!.easter_egg.title }}</span>
            </div>
            <div class="egg-desc">{{ battleData!.easter_egg.description }}</div>
            <div class="egg-bonus">+{{ battleData!.easter_egg.bonus_score }} 羁绊加成</div>
            <div class="egg-effect">{{ battleData!.easter_egg.effect }}</div>
          </div>
          <div class="result-actions">
            <button class="result-btn secondary" @click="showResult = false">
              查看战报
            </button>
            <button class="result-btn primary" @click="$router.push('/')">
              返回首页
            </button>
          </div>
        </div>
      </div>
    </transition>

    <!-- Error state -->
    <div v-if="phase === 'error'" class="error-phase">
      <div class="error-icon">⚠️</div>
      <p class="error-text">{{ error }}</p>
      <button class="action-btn" @click="$router.back()">返回</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import gsap from 'gsap'
import { startBattle, type BattleResponse } from '../api'
import HpBar from '../components/HpBar.vue'
import BattleRound from '../components/BattleRound.vue'
import { playSound, stopHeartbeat, initAudio, setMuted, isMuted } from '../game/sound'
import { getElementInfo, getAdvantageType } from '../game/elements'
import { screenShake, screenFlash, showDamageNumber, lowHpPulse, vibrate } from '../game/effects'
import { impactSparks, criticalExplosion, victoryConfetti, easterEggEffect } from '../game/particles'

const route = useRoute()

// Phase control
const phase = ref<'matching' | 'intro' | 'battle' | 'error'>('matching')
const error = ref('')
const battleData = ref<BattleResponse['data'] | null>(null)
const currentRound = ref(0)
const showResult = ref(false)
const showFinisher = ref(false)
const finisherDamage = ref(0)

// Battle state
const myHp = ref(100)
const opponentHp = ref(100)
const currentAction = ref('')
const roundPhases = ref<number[]>([])

// Refs
const battleViewRef = ref<HTMLElement>()
const battleRoundsRef = ref<HTMLElement>()
const myFighterRef = ref<HTMLElement>()
const enemyFighterRef = ref<HTMLElement>()
const stageCenterRef = ref<HTMLElement>()
const introLeftRef = ref<HTMLElement>()
const introRightRef = ref<HTMLElement>()
const introClashRef = ref<HTMLElement>()
const introTitleRef = ref<HTMLElement>()
const resultCardRef = ref<HTMLElement>()

// Sound
const soundMuted = ref(isMuted())
function toggleMute() {
  soundMuted.value = !soundMuted.value
  setMuted(soundMuted.value)
}

// Matching text
const matchingText = ref('正在匹配中')
let textTimer: number | null = null
let battleTimer: ReturnType<typeof setTimeout> | null = null

function startMatchingTextAnimation() {
  let dots = 0
  textTimer = window.setInterval(() => {
    dots = (dots + 1) % 4
    matchingText.value = '正在匹配中' + '.'.repeat(dots)
  }, 500)
}

function stopMatchingTextAnimation() {
  if (textTimer) {
    clearInterval(textTimer)
    textTimer = null
  }
}

const isWin = computed(() => {
  if (!battleData.value) return false
  return battleData.value.winner === battleData.value.my_card.id
})

const introAdvantage = computed(() => {
  if (!battleData.value) return 'neutral'
  return getAdvantageType(battleData.value.my_card.element, battleData.value.opponent_card.element)
})

onMounted(async () => {
  initAudio()
  const cardId = route.query.card_id as string
  if (!cardId) {
    error.value = '请先选择一张卡牌'
    phase.value = 'error'
    return
  }

  startMatchingTextAnimation()
  playSound('match_heartbeat')

  try {
    const res = await startBattle(cardId)
    if (res.code === 0) {
      stopHeartbeat()
      stopMatchingTextAnimation()
      playSound('match_found')
      battleData.value = res.data

      // Transition to intro
      await new Promise(r => setTimeout(r, 600))
      phase.value = 'intro'
      await nextTick()
      await playIntroAnimation()

      // Transition to battle
      phase.value = 'battle'
      await nextTick()
      await new Promise(r => setTimeout(r, 500))
      playBattle()
    } else {
      stopHeartbeat()
      stopMatchingTextAnimation()
      error.value = res.msg || '对战失败'
      phase.value = 'error'
    }
  } catch (err: any) {
    stopHeartbeat()
    stopMatchingTextAnimation()
    error.value = err.message || '网络错误'
    phase.value = 'error'
  }
})

onUnmounted(() => {
  stopMatchingTextAnimation()
  stopHeartbeat()
  lowHpPulse(false)
  if (battleTimer) clearTimeout(battleTimer)
})

// === CLASH INTRO ANIMATION ===
async function playIntroAnimation() {
  return new Promise<void>((resolve) => {
    const tl = gsap.timeline({ onComplete: resolve })

    // Cards fly in from sides
    if (introLeftRef.value) {
      tl.fromTo(introLeftRef.value,
        { x: -200, opacity: 0, rotation: -15 },
        { x: 0, opacity: 1, rotation: 0, duration: 0.5, ease: 'back.out(1.5)' },
        0
      )
    }
    if (introRightRef.value) {
      tl.fromTo(introRightRef.value,
        { x: 200, opacity: 0, rotation: 15 },
        { x: 0, opacity: 1, rotation: 0, duration: 0.5, ease: 'back.out(1.5)' },
        0
      )
    }

    // VS clash in center
    if (introClashRef.value) {
      tl.fromTo(introClashRef.value,
        { scale: 0, opacity: 0 },
        { scale: 1.3, opacity: 1, duration: 0.3, ease: 'back.out(3)' },
        0.4
      )
      tl.to(introClashRef.value, { scale: 1, duration: 0.15 }, 0.7)
    }

    // Screen shake on clash
    tl.call(() => {
      screenShake('normal')
      vibrate(100)
      impactSparks(window.innerWidth / 2, window.innerHeight / 2, 15, '#fbbf24')
    }, [], 0.5)

    // Title appears
    if (introTitleRef.value) {
      tl.fromTo(introTitleRef.value,
        { y: 30, opacity: 0, scale: 0.5 },
        { y: 0, opacity: 1, scale: 1, duration: 0.4, ease: 'back.out(2)' },
        0.8
      )
    }

    // Hold for a moment then fade
    tl.to({}, { duration: 1.5 })
  })
}

function scrollRounds() {
  nextTick(() => {
    if (battleRoundsRef.value) {
      battleRoundsRef.value.scrollTop = battleRoundsRef.value.scrollHeight
    }
  })
}

// === BATTLE PLAYBACK ===
function playBattle() {
  if (!battleData.value) return
  const reports = battleData.value.reports
  let round = 0

  function playRound() {
    if (round >= reports.length) {
      setTimeout(() => showBattleResult(), 800)
      return
    }

    const currentIdx = round
    const report = reports[currentIdx]
    const dmg = report.final_damage || report.damage
    const isCritical = dmg >= 30
    const hasDefense = !!report.defense
    const isMyAttack = report.attacker === battleData.value!.my_card.name
    const isLastRound = currentIdx === reports.length - 1

    currentRound.value = currentIdx + 1

    // Phase 1: Show attacker + skill in round card
    const newPhases = [...roundPhases.value]
    newPhases[currentIdx] = 1
    roundPhases.value = newPhases
    scrollRounds()

    // === ROUND ANIMATION TIMELINE ===

    // 0ms: Round start + show skill name
    playSound('round_start')
    currentAction.value = report.action

    // Attacker lunges forward
    const attackerEl = isMyAttack ? myFighterRef.value : enemyFighterRef.value
    const defenderEl = isMyAttack ? enemyFighterRef.value : myFighterRef.value

    if (attackerEl) {
      gsap.timeline()
        .to(attackerEl, {
          x: isMyAttack ? 15 : -15,
          scale: 1.05,
          duration: 0.2,
          ease: 'power2.out',
        })
        .to(attackerEl, {
          x: 0,
          scale: 1,
          duration: 0.3,
          ease: 'elastic.out(1, 0.5)',
        })
    }

    // 500ms: Impact on defender
    setTimeout(() => {
      // Finishing blow check
      if (isLastRound && isCritical) {
        triggerFinisher(dmg)
      }

      if (hasDefense) {
        playSound('defense_block')
        if (defenderEl) {
          gsap.to(defenderEl, {
            filter: 'brightness(1.5)',
            duration: 0.1,
            yoyo: true,
            repeat: 1,
          })
        }
      } else if (isCritical) {
        playSound('critical_hit')
        screenShake('heavy')
        screenFlash('rgba(244, 63, 94, 0.3)')
        vibrate([50, 30, 100])
        criticalExplosion(window.innerWidth / 2, window.innerHeight * 0.3)
        // Defender recoils
        if (defenderEl) {
          gsap.timeline()
            .to(defenderEl, {
              x: isMyAttack ? 10 : -10,
              filter: 'brightness(2)',
              duration: 0.1,
            })
            .to(defenderEl, {
              x: 0,
              filter: 'brightness(1)',
              duration: 0.4,
              ease: 'elastic.out(1, 0.5)',
            })
        }
      } else {
        playSound('attack_hit')
        screenShake('light')
        vibrate(50)
        impactSparks(
          window.innerWidth / 2 + (isMyAttack ? 60 : -60),
          window.innerHeight * 0.28,
          8
        )
        // Defender shakes
        if (defenderEl) {
          gsap.timeline()
            .to(defenderEl, {
              x: isMyAttack ? 5 : -5,
              duration: 0.08,
            })
            .to(defenderEl, {
              x: 0,
              duration: 0.3,
              ease: 'elastic.out(1, 0.5)',
            })
        }
      }

      // Damage number
      showDamageNumber(
        document.body,
        dmg,
        isCritical,
        window.innerWidth / 2 + (isMyAttack ? 80 : -80),
        window.innerHeight * 0.25
      )

      currentAction.value = ''

      // Phase 2: Reveal trash talk in round card
      roundPhases.value = [...roundPhases.value.slice(0, currentIdx), 2, ...roundPhases.value.slice(currentIdx + 1)]
      scrollRounds()
    }, 500)

    // 1000ms: HP decrease + show damage in round card
    setTimeout(() => {
      playSound('damage_tick')
      if (isMyAttack) {
        opponentHp.value = Math.max(0, opponentHp.value - dmg)
      } else {
        myHp.value = Math.max(0, myHp.value - dmg)
      }

      // Phase 3: Reveal damage result
      roundPhases.value = [...roundPhases.value.slice(0, currentIdx), 3, ...roundPhases.value.slice(currentIdx + 1)]
      scrollRounds()

      // Low HP effects
      if (myHp.value <= 30 && myHp.value > 0) {
        playSound('hp_low')
        lowHpPulse(true)
      }
    }, 1000)

    // 1500ms: Defense reveal (if any)
    if (hasDefense) {
      setTimeout(() => {
        roundPhases.value = [...roundPhases.value.slice(0, currentIdx), 4, ...roundPhases.value.slice(currentIdx + 1)]
        scrollRounds()
      }, 1500)
    }

    round++
    // Next round
    battleTimer = setTimeout(playRound, isLastRound ? 3500 : 2500)
  }

  playRound()
}

// === FINISHING BLOW ===
function triggerFinisher(damage: number) {
  finisherDamage.value = damage
  showFinisher.value = true
  screenFlash('rgba(255, 255, 255, 0.5)')
  vibrate([100, 50, 200])

  // Slow-mo feel
  setTimeout(() => {
    showFinisher.value = false
  }, 1500)
}

// === RESULT ===
function showBattleResult() {
  lowHpPulse(false)
  showResult.value = true

  if (isWin.value) {
    playSound('victory')
    victoryConfetti()
    vibrate([100, 50, 100, 50, 200])
  } else {
    playSound('defeat')
    screenShake('light')
    vibrate([200, 100, 200])
  }

  // Easter egg
  if (battleData.value?.easter_egg) {
    setTimeout(() => {
      playSound('easter_egg')
      easterEggEffect()
    }, 800)
  }
}
</script>

<style scoped>
.battle-view {
  min-height: 100vh;
  background: var(--bg-deep);
  position: relative;
  overflow: hidden;
}

/* ============= MATCHING PHASE ============= */
.matching-phase {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 20px;
  overflow: hidden;
}

.match-mute {
  position: absolute;
  top: 16px;
  right: 16px;
  z-index: 10;
}

.match-bg-effect {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(circle at 30% 40%, rgba(139, 92, 246, 0.08) 0%, transparent 50%),
    radial-gradient(circle at 70% 60%, rgba(244, 63, 94, 0.06) 0%, transparent 50%);
  animation: bg-shift 6s infinite ease-in-out;
}

@keyframes bg-shift {
  0%, 100% { opacity: 0.6; }
  50% { opacity: 1; }
}

.match-arena {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 24px;
  margin-bottom: 48px;
}

.fighter-slot { text-align: center; }

.slot-frame {
  width: 80px;
  height: 100px;
  border-radius: 14px;
  border: 2px solid var(--primary);
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(139, 92, 246, 0.08);
  margin-bottom: 8px;
}

.slot-frame.scanning {
  border-color: var(--accent);
  background: rgba(244, 63, 94, 0.08);
  animation: scan-pulse 1.5s infinite;
}

@keyframes scan-pulse {
  0%, 100% { box-shadow: 0 0 0 0 rgba(244, 63, 94, 0.3); }
  50% { box-shadow: 0 0 20px 4px rgba(244, 63, 94, 0.2); }
}

.slot-icon { font-size: 32px; }
.slot-label { font-size: 12px; color: var(--text-muted); font-weight: 600; }

.match-center {
  position: relative;
  width: 60px;
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.energy-ring { position: absolute; inset: 0; }

.ring {
  position: absolute;
  inset: 0;
  border: 2px solid transparent;
  border-radius: 50%;
  border-top-color: var(--primary);
  animation: ring-spin 2s linear infinite;
}

.r2 { inset: 6px; border-top-color: var(--accent); animation-direction: reverse; animation-duration: 1.5s; }
.r3 { inset: 12px; border-top-color: var(--gold); animation-duration: 1s; }

@keyframes ring-spin { to { transform: rotate(360deg); } }

.vs-text {
  font-family: 'Orbitron', monospace;
  font-size: 14px;
  font-weight: 800;
  color: var(--accent);
  z-index: 1;
}

.match-status { position: relative; z-index: 1; text-align: center; width: 100%; max-width: 280px; }
.status-text { font-size: 18px; font-weight: 700; color: var(--text); margin-bottom: 16px; }
.status-bar { height: 3px; background: var(--bg-panel); border-radius: 2px; overflow: hidden; margin-bottom: 12px; }
.status-fill { height: 100%; background: linear-gradient(90deg, var(--primary), var(--accent)); border-radius: 2px; animation: fill-scan 2s infinite ease-in-out; }

@keyframes fill-scan {
  0% { width: 0%; margin-left: 0%; }
  50% { width: 60%; margin-left: 20%; }
  100% { width: 0%; margin-left: 100%; }
}

.status-hint { font-size: 13px; color: var(--text-muted); }

/* ============= INTRO PHASE ============= */
.intro-phase {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 20px;
  overflow: hidden;
}

.intro-bg {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at center, rgba(244, 63, 94, 0.1), transparent 70%);
}

.intro-fighters {
  display: flex;
  align-items: center;
  gap: 16px;
  z-index: 1;
}

.intro-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.intro-card img {
  width: 100px;
  height: 100px;
  border-radius: 16px;
  object-fit: cover;
  border: 3px solid rgba(139, 92, 246, 0.5);
  box-shadow: 0 0 20px rgba(139, 92, 246, 0.3);
}

.intro-card.right img {
  border-color: rgba(244, 63, 94, 0.5);
  box-shadow: 0 0 20px rgba(244, 63, 94, 0.3);
}

.intro-placeholder {
  width: 100px;
  height: 100px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #7c3aed, #ec4899);
  font-size: 36px;
  font-weight: 900;
  color: #fff;
}

.intro-name {
  font-size: 16px;
  font-weight: 700;
  color: #fff;
  text-align: center;
  max-width: 100px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.intro-score {
  font-family: 'Orbitron', monospace;
  font-size: 12px;
  color: var(--gold);
}

.intro-clash {
  position: relative;
  width: 60px;
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.clash-text {
  font-family: 'Orbitron', monospace;
  font-size: 24px;
  font-weight: 900;
  color: var(--accent);
  text-shadow: 0 0 20px rgba(244, 63, 94, 0.5);
}

.clash-spark {
  position: absolute;
  inset: -10px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(251, 191, 36, 0.3), transparent 70%);
  animation: spark-pulse 0.5s ease-out;
}

@keyframes spark-pulse {
  0% { transform: scale(0); opacity: 1; }
  100% { transform: scale(2); opacity: 0; }
}

.intro-title {
  margin-top: 32px;
  font-family: 'Orbitron', monospace;
  font-size: 22px;
  font-weight: 900;
  letter-spacing: 4px;
  color: var(--gold);
  text-shadow: 0 0 20px rgba(251, 191, 36, 0.4);
  z-index: 1;
}

/* ============= BATTLE STAGE ============= */
.stage-phase {
  display: flex;
  flex-direction: column;
  height: 100vh;
  padding: 0 16px;
  overflow: hidden;
}

.arena-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 0;
  flex-shrink: 0;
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

.arena-title { font-size: 16px; font-weight: 700; color: var(--text); }

.header-right { display: flex; align-items: center; gap: 8px; }

.mute-btn {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-panel);
  border: 1px solid var(--border-glow);
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
}

.round-indicator {
  display: flex;
  flex-direction: column;
  align-items: center;
  background: var(--bg-panel);
  border: 1px solid var(--border-glow);
  border-radius: 10px;
  padding: 4px 12px;
}

.round-label { font-family: 'Orbitron', monospace; font-size: 8px; color: var(--text-muted); letter-spacing: 1px; }
.round-current { font-family: 'Orbitron', monospace; font-size: 16px; font-weight: 800; color: var(--primary-light); }

/* Battle Stage */
.battle-stage {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 8px;
  margin-bottom: 12px;
  background: linear-gradient(180deg, rgba(139, 92, 246, 0.05), rgba(244, 63, 94, 0.03));
  border-radius: 16px;
  border: 1px solid rgba(139, 92, 246, 0.1);
  flex-shrink: 0;
}

.stage-fighter {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  width: 100px;
}

.stage-card-frame {
  position: relative;
  border-radius: 14px;
  overflow: hidden;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.stage-fighter.mine .stage-card-frame {
  border: 2px solid rgba(6, 182, 212, 0.5);
  box-shadow: 0 0 15px rgba(6, 182, 212, 0.2);
}

.stage-fighter.enemy .stage-card-frame {
  border: 2px solid rgba(244, 63, 94, 0.5);
  box-shadow: 0 0 15px rgba(244, 63, 94, 0.2);
}

.stage-img {
  width: 60px;
  height: 60px;
  object-fit: cover;
  display: block;
}

.stage-placeholder {
  width: 60px;
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #7c3aed, #ec4899);
  font-size: 26px;
  font-weight: 900;
  color: #fff;
}

.stage-name {
  font-size: 13px;
  font-weight: 700;
  color: #fff;
  text-align: center;
  max-width: 100px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.stage-center {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 80px;
}

.vs-badge {
  font-family: 'Orbitron', monospace;
  font-size: 14px;
  font-weight: 800;
  color: var(--text-muted);
  background: var(--bg-deep);
  border: 1px solid var(--border-glow);
  border-radius: 8px;
  padding: 6px 12px;
}

.action-display {
  text-align: center;
  animation: action-flash 0.5s ease-out;
}

.action-skill {
  font-size: 14px;
  font-weight: 700;
  color: var(--accent);
  text-shadow: 0 0 8px rgba(244, 63, 94, 0.4);
  white-space: nowrap;
}

@keyframes action-flash {
  0% { opacity: 0; transform: scale(0.5); }
  50% { opacity: 1; transform: scale(1.2); }
  100% { opacity: 1; transform: scale(1); }
}

/* Battle rounds (persistent) */
.battle-rounds {
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 4px 4px 24px;
  scroll-behavior: smooth;
}

.battle-rounds::-webkit-scrollbar {
  width: 4px;
}

.battle-rounds::-webkit-scrollbar-track {
  background: transparent;
}

.battle-rounds::-webkit-scrollbar-thumb {
  background: rgba(139, 92, 246, 0.3);
  border-radius: 2px;
}

/* ============= FINISHING BLOW ============= */
.finisher-overlay {
  position: fixed;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.7);
  z-index: 90;
}

.finisher-spotlight {
  position: absolute;
  width: 200px;
  height: 200px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(244, 63, 94, 0.3), transparent 70%);
  animation: spotlight-pulse 0.5s ease-out;
}

@keyframes spotlight-pulse {
  0% { transform: scale(0); opacity: 1; }
  100% { transform: scale(3); opacity: 0; }
}

.finisher-text {
  font-family: 'Orbitron', monospace;
  font-size: 28px;
  font-weight: 900;
  color: #fff;
  letter-spacing: 6px;
  text-shadow: 0 0 20px rgba(244, 63, 94, 0.8), 0 0 40px rgba(244, 63, 94, 0.4);
  animation: finisher-slam 0.4s cubic-bezier(0.4, 0, 0.2, 1);
}

@keyframes finisher-slam {
  0% { transform: scale(3); opacity: 0; }
  60% { transform: scale(0.9); opacity: 1; }
  100% { transform: scale(1); }
}

.finisher-damage {
  font-family: 'Orbitron', monospace;
  font-size: 48px;
  font-weight: 900;
  color: #ff2d55;
  text-shadow: 0 0 30px rgba(255, 45, 85, 0.6);
  margin-top: 12px;
  animation: damage-bounce 0.5s cubic-bezier(0.4, 0, 0.2, 1) 0.3s both;
}

@keyframes damage-bounce {
  0% { transform: scale(0); }
  70% { transform: scale(1.3); }
  100% { transform: scale(1); }
}

.finish-fade-enter-active { transition: all 0.2s ease; }
.finish-fade-leave-active { transition: all 0.3s ease; }
.finish-fade-enter-from { opacity: 0; }
.finish-fade-leave-to { opacity: 0; }

/* ============= RESULT ============= */
.result-overlay {
  position: fixed;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.85);
  z-index: 100;
  padding: 20px;
}

.result-card {
  position: relative;
  text-align: center;
  padding: 40px 24px 24px;
  border-radius: 24px;
  width: 100%;
  max-width: 320px;
}

.result-card.victory {
  background: linear-gradient(135deg, rgba(16, 185, 129, 0.1), rgba(6, 182, 212, 0.1));
  border: 1px solid rgba(16, 185, 129, 0.3);
  box-shadow: 0 0 40px rgba(16, 185, 129, 0.15);
}

.result-card.defeat {
  background: linear-gradient(135deg, rgba(244, 63, 94, 0.1), rgba(139, 92, 246, 0.1));
  border: 1px solid rgba(244, 63, 94, 0.3);
  box-shadow: 0 0 40px rgba(244, 63, 94, 0.15);
}

.result-icon { font-size: 56px; margin-bottom: 16px; }

.result-title { font-size: 32px; font-weight: 900; margin-bottom: 4px; }
.victory .result-title { color: var(--green-light); }
.defeat .result-title { color: var(--accent); }

.result-subtitle {
  font-family: 'Orbitron', monospace;
  font-size: 12px;
  letter-spacing: 4px;
  color: var(--text-muted);
  margin-bottom: 20px;
}

.score-change {
  font-family: 'Orbitron', monospace;
  font-size: 20px;
  font-weight: 700;
  margin-bottom: 28px;
}

.score-change.positive { color: var(--gold); }
.score-change.negative { color: var(--accent); }

/* Easter egg */
.easter-egg-card {
  margin-bottom: 20px;
  padding: 14px;
  background: linear-gradient(135deg, rgba(251, 191, 36, 0.08), rgba(139, 92, 246, 0.08));
  border: 1px solid rgba(251, 191, 36, 0.3);
  border-radius: 12px;
}

.egg-header { display: flex; align-items: center; justify-content: center; gap: 6px; margin-bottom: 8px; }
.egg-icon { font-size: 18px; }
.egg-title { font-size: 15px; font-weight: 700; color: var(--gold); }
.egg-desc { font-size: 12px; color: var(--text-dim); margin-bottom: 6px; line-height: 1.4; }
.egg-bonus { font-family: 'Orbitron', monospace; font-size: 14px; font-weight: 700; color: var(--gold); margin-bottom: 4px; }
.egg-effect { font-size: 11px; color: var(--primary-light); font-style: italic; }

.result-close {
  position: absolute;
  top: 12px;
  right: 12px;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: 50%;
  color: var(--text-muted);
  cursor: pointer;
  transition: all 0.2s;
}

.result-close:active {
  transform: scale(0.9);
  background: rgba(255, 255, 255, 0.15);
}

.result-close svg {
  width: 16px;
  height: 16px;
}

.result-actions {
  display: flex;
  gap: 10px;
}

.result-btn {
  flex: 1;
  padding: 14px;
  border: none;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  font-family: inherit;
  transition: transform 0.2s;
}

.result-btn.primary {
  background: linear-gradient(135deg, #8b5cf6, #7c3aed);
  color: #fff;
}

.result-btn.secondary {
  background: rgba(139, 92, 246, 0.12);
  border: 1px solid rgba(139, 92, 246, 0.3);
  color: var(--primary-light);
}

.result-btn:active { transform: scale(0.96); }

.result-pop-enter-active { transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1); }
.result-pop-leave-active { transition: all 0.3s ease; }
.result-pop-enter-from { opacity: 0; }
.result-pop-leave-to { opacity: 0; }

/* ============= ERROR ============= */
.error-phase {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 40px 20px;
  text-align: center;
}

.error-icon { font-size: 48px; margin-bottom: 16px; }
.error-text { font-size: 16px; color: var(--accent); margin-bottom: 24px; }

.action-btn {
  padding: 12px 24px;
  background: var(--bg-panel);
  border: 1px solid var(--border-glow);
  border-radius: 12px;
  color: var(--text);
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  font-family: inherit;
}

/* ============= ELEMENT BADGES ============= */
.intro-element {
  font-size: 13px;
  font-weight: 700;
  margin-top: 4px;
}

.intro-advantage {
  text-align: center;
  margin: 8px 0;
}

.adv-text {
  font-size: 13px;
  font-weight: 700;
  padding: 4px 12px;
  border-radius: 20px;
}

.adv-text.win {
  color: #fbbf24;
  background: rgba(251, 191, 36, 0.1);
  border: 1px solid rgba(251, 191, 36, 0.3);
}

.adv-text.lose {
  color: #6b7280;
  background: rgba(107, 114, 128, 0.1);
  border: 1px solid rgba(107, 114, 128, 0.3);
}

.stage-element {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1.5px solid;
  border-radius: 50%;
  font-size: 14px;
  background: var(--bg-deep);
}
</style>
