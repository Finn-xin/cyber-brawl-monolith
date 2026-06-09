<template>
  <div class="hp-bar-wrapper">
    <div class="hp-bar">
      <div class="hp-fill" :style="{ width: percentage + '%' }" :class="hpClass">
        <div class="hp-shine"></div>
      </div>
      <div class="hp-segments">
        <span v-for="i in 4" :key="i" class="segment"></span>
      </div>
    </div>
    <div class="hp-text">
      <span class="hp-value" :class="hpClass">{{ current }}</span>
      <span class="hp-separator">/</span>
      <span class="hp-max">{{ max }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ current: number; max: number }>()

const percentage = computed(() => Math.max(0, (props.current / props.max) * 100))
const hpClass = computed(() => {
  if (percentage.value > 60) return 'high'
  if (percentage.value > 30) return 'mid'
  return 'low'
})
</script>

<style scoped>
.hp-bar-wrapper {
  display: flex;
  align-items: center;
  gap: 8px;
}

.hp-bar {
  position: relative;
  flex: 1;
  height: 14px;
  background: rgba(15, 15, 35, 0.8);
  border-radius: 7px;
  overflow: hidden;
  border: 1px solid rgba(139, 92, 246, 0.2);
}

.hp-fill {
  height: 100%;
  border-radius: 7px;
  transition: width 0.8s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
}

.hp-fill.high {
  background: linear-gradient(90deg, #059669, #10b981, #34d399);
  box-shadow: 0 0 8px rgba(16, 185, 129, 0.4);
}

.hp-fill.mid {
  background: linear-gradient(90deg, #d97706, #f59e0b, #fbbf24);
  box-shadow: 0 0 8px rgba(245, 158, 11, 0.4);
}

.hp-fill.low {
  background: linear-gradient(90deg, #dc2626, #ef4444, #f87171);
  box-shadow: 0 0 8px rgba(239, 68, 68, 0.4);
  animation: hp-pulse 1s infinite;
}

@keyframes hp-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}

.hp-shine {
  position: absolute;
  top: 0;
  left: -100%;
  width: 60%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
  animation: shine 3s infinite;
}

@keyframes shine {
  0% { left: -100%; }
  50%, 100% { left: 200%; }
}

.hp-segments {
  position: absolute;
  inset: 0;
  display: flex;
  justify-content: space-evenly;
  pointer-events: none;
}

.segment {
  width: 1px;
  height: 100%;
  background: rgba(0, 0, 0, 0.3);
}

.hp-text {
  font-family: 'Orbitron', monospace;
  font-size: 11px;
  white-space: nowrap;
  min-width: 50px;
  text-align: right;
}

.hp-value {
  font-weight: 700;
}

.hp-value.high { color: var(--green-light); }
.hp-value.mid { color: var(--gold); }
.hp-value.low { color: #f87171; }

.hp-separator {
  color: var(--text-muted);
  margin: 0 1px;
}

.hp-max {
  color: var(--text-muted);
}
</style>
