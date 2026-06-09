<template>
  <div class="round-card" :class="{ active: phase >= 1, 'has-defense': report.defense }">
    <!-- Round number badge -->
    <div class="round-badge">
      <span class="round-num">{{ report.round }}</span>
    </div>

    <div class="round-body">
      <!-- Phase 1: Attacker + skill name -->
      <div class="attack-section" v-if="phase >= 1">
        <div class="attacker-name">{{ report.attacker }}</div>
        <div class="action-line">
          <span class="action-icon">{{ elementIcon }}</span>
          <span class="action-name">{{ report.action }}</span>
          <span v-if="report.element_advantage === 'advantage'" class="adv-badge up">▲ 属性克制</span>
          <span v-else-if="report.element_advantage === 'disadvantage'" class="adv-badge down">▼ 属性被克</span>
        </div>
      </div>

      <!-- Phase 2: Trash talk -->
      <transition name="fade-up">
        <div class="trash-talk" v-if="phase >= 2">
          <span class="quote-mark">"</span>
          {{ report.trash_talk }}
          <span class="quote-mark">"</span>
        </div>
      </transition>

      <!-- Phase 3: Damage result -->
      <transition name="fade-up">
        <div class="damage-section" v-if="phase >= 3">
          <div v-if="report.defense" class="damage-calc">
            <span class="original-damage">{{ report.damage }}</span>
            <span class="arrow">→</span>
            <span class="final-damage" :class="advantageClass">-{{ report.final_damage }} HP</span>
          </div>
          <div v-else class="damage-direct">
            <span class="final-damage" :class="advantageClass">-{{ report.final_damage || report.damage }} HP</span>
          </div>
        </div>
      </transition>

      <!-- Phase 4: Defense section -->
      <transition name="fade-up">
        <div v-if="report.defense && phase >= 4" class="defense-section">
          <div class="defense-divider">
            <span class="shield-icon">🛡️</span>
            <span class="defense-label">防御反应</span>
          </div>
          <div class="defense-action">{{ report.defense }}</div>
          <div v-if="report.defense_talk" class="defense-talk">
            <span class="quote-mark">"</span>
            {{ report.defense_talk }}
            <span class="quote-mark">"</span>
          </div>
        </div>
      </transition>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { getElementInfo } from '../game/elements'
import type { RoundReport } from '../api'

const props = defineProps<{
  report: RoundReport
  /** Reveal phase: 0=hidden, 1=attacker+skill, 2=trash talk, 3=damage, 4=defense */
  phase: number
}>()

const elementIcon = computed(() => {
  const info = getElementInfo(props.report.skill_element || '')
  return info ? info.icon : '⚔️'
})

const advantageClass = computed(() => {
  if (props.report.element_advantage === 'advantage') return 'dmg-advantage'
  if (props.report.element_advantage === 'disadvantage') return 'dmg-disadvantage'
  return ''
})
</script>

<style scoped>
.round-card {
  position: relative;
  padding: 14px 14px 14px 44px;
  background: var(--bg-panel);
  border-radius: 14px;
  border: 1px solid rgba(139, 92, 246, 0.1);
  opacity: 0;
  transform: translateX(-20px);
  transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
}

.round-card.active {
  opacity: 1;
  transform: translateX(0);
}

.round-card.has-defense {
  border-color: rgba(6, 182, 212, 0.2);
}

/* Round badge */
.round-badge {
  position: absolute;
  left: 10px;
  top: 14px;
  width: 26px;
  height: 26px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(139, 92, 246, 0.15);
  border: 1px solid rgba(139, 92, 246, 0.3);
  border-radius: 8px;
}

.round-num {
  font-family: 'Orbitron', monospace;
  font-size: 12px;
  font-weight: 700;
  color: var(--primary-light);
}

/* Attack section */
.attack-section {
  margin-bottom: 8px;
}

.attacker-name {
  font-size: 15px;
  font-weight: 700;
  color: var(--accent);
  margin-bottom: 4px;
}

.action-line {
  display: flex;
  align-items: center;
  gap: 6px;
}

.action-icon {
  font-size: 14px;
}

.action-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text);
}

.trash-talk {
  font-size: 13px;
  color: var(--gold);
  font-style: italic;
  padding: 8px 12px;
  background: rgba(251, 191, 36, 0.06);
  border-left: 2px solid rgba(251, 191, 36, 0.3);
  border-radius: 0 8px 8px 0;
  line-height: 1.6;
  margin-top: 6px;
  word-break: break-word;
}

.quote-mark {
  color: rgba(251, 191, 36, 0.4);
  font-size: 16px;
}

/* Defense section */
.defense-section {
  margin-top: 10px;
  padding: 10px 12px;
  background: rgba(6, 182, 212, 0.06);
  border: 1px solid rgba(6, 182, 212, 0.15);
  border-radius: 10px;
}

.defense-divider {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 6px;
}

.shield-icon {
  font-size: 14px;
}

.defense-label {
  font-size: 11px;
  font-weight: 700;
  color: var(--cyan);
  text-transform: uppercase;
  letter-spacing: 1px;
}

.defense-action {
  font-size: 14px;
  font-weight: 600;
  color: var(--cyan-light);
  margin-bottom: 4px;
}

.defense-talk {
  font-size: 12px;
  color: var(--cyan-light);
  font-style: italic;
  opacity: 0.8;
  word-break: break-word;
  line-height: 1.5;
}

/* Damage */
.damage-section {
  margin-top: 10px;
}

.damage-calc {
  display: flex;
  align-items: center;
  gap: 8px;
}

.original-damage {
  font-family: 'Orbitron', monospace;
  font-size: 14px;
  color: var(--text-muted);
  text-decoration: line-through;
}

.arrow {
  color: var(--text-muted);
  font-size: 12px;
}

.final-damage {
  font-family: 'Orbitron', monospace;
  font-size: 18px;
  font-weight: 800;
  color: var(--accent);
  text-shadow: 0 0 8px rgba(244, 63, 94, 0.3);
}

.damage-direct .final-damage {
  font-size: 18px;
}

/* Fade up transition */
.fade-up-enter-active {
  transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
}

.fade-up-enter-from {
  opacity: 0;
  transform: translateY(8px);
}

.adv-badge {
  font-size: 11px;
  font-weight: 700;
  margin-left: 6px;
  padding: 1px 6px;
  border-radius: 4px;
}

.adv-badge.up {
  color: #fbbf24;
  background: rgba(251, 191, 36, 0.12);
}

.adv-badge.down {
  color: #6b7280;
  background: rgba(107, 114, 128, 0.12);
}

.dmg-advantage {
  color: #fbbf24 !important;
  text-shadow: 0 0 8px rgba(251, 191, 36, 0.4) !important;
}

.dmg-disadvantage {
  color: #6b7280 !important;
  text-shadow: none !important;
}
</style>
