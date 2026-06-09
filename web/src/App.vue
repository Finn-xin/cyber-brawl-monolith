<template>
  <router-view v-slot="{ Component }">
    <transition name="page-fade" mode="out-in">
      <component :is="Component" />
    </transition>
  </router-view>
</template>

<script setup lang="ts">
</script>

<style>
@import url('https://fonts.googleapis.com/css2?family=Orbitron:wght@400;600;800;900&family=Noto+Sans+SC:wght@300;400;500;700;900&display=swap');

:root {
  --bg-deep: #0a0a1a;
  --bg-card: #111128;
  --bg-panel: #161638;
  --border-glow: #2d1b69;
  --primary: #8b5cf6;
  --primary-light: #a78bfa;
  --accent: #f43f5e;
  --accent-glow: #ff2d55;
  --gold: #fbbf24;
  --gold-light: #fde68a;
  --cyan: #06b6d4;
  --cyan-light: #67e8f9;
  --green: #10b981;
  --green-light: #6ee7b7;
  --text: #e2e8f0;
  --text-dim: #94a3b8;
  --text-muted: #64748b;
  --hp-high: linear-gradient(90deg, #10b981, #34d399);
  --hp-mid: linear-gradient(90deg, #f59e0b, #fbbf24);
  --hp-low: linear-gradient(90deg, #ef4444, #f87171);
  --shadow-glow: 0 0 20px rgba(139, 92, 246, 0.3);
  --shadow-accent: 0 0 20px rgba(244, 63, 94, 0.3);
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'Noto Sans SC', -apple-system, BlinkMacSystemFont, sans-serif;
  background: var(--bg-deep);
  color: var(--text);
  min-height: 100vh;
  overflow-x: hidden;
}

/* Page transitions */
.page-fade-enter-active,
.page-fade-leave-active {
  transition: opacity 0.3s ease, transform 0.3s ease;
}
.page-fade-enter-from {
  opacity: 0;
  transform: translateY(10px);
}
.page-fade-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}

/* Override vant styles for dark theme */
:root:root {
  --van-nav-bar-background: transparent;
  --van-nav-bar-title-text-color: #e2e8f0;
  --van-nav-bar-icon-color: #a78bfa;
  --van-button-primary-background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  --van-button-primary-border-color: transparent;
  --van-loading-spinner-color: #8b5cf6;
  --van-overlay-background: rgba(0, 0, 0, 0.85);
}

/* Scrollbar styling */
::-webkit-scrollbar {
  width: 4px;
}
::-webkit-scrollbar-track {
  background: transparent;
}
::-webkit-scrollbar-thumb {
  background: #2d1b69;
  border-radius: 4px;
}
</style>
