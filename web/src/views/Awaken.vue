<template>
  <div class="awaken-view">
    <!-- Header -->
    <div class="page-header">
      <button class="back-btn" @click="$router.back()">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M19 12H5M12 19l-7-7 7-7"/>
        </svg>
      </button>
      <div class="page-title">卡牌觉醒</div>
      <div class="header-spacer"></div>
    </div>

    <!-- Upload phase -->
    <div v-if="!result" class="upload-phase">
      <div class="upload-card" @click="triggerUpload">
        <div v-if="previewUrl" class="preview-container">
          <img :src="previewUrl" class="preview-img" />
          <div class="preview-overlay">
            <span>点击更换</span>
          </div>
        </div>
        <div v-else class="upload-placeholder">
          <div class="upload-icon-ring">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
              <path d="M23 19a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4l2-3h6l2 3h4a2 2 0 0 1 2 2z"/>
              <circle cx="12" cy="13" r="4"/>
            </svg>
          </div>
          <p class="upload-title">拍照觉醒</p>
          <p class="upload-desc">拍下身边的任意物品<br/>AI将赋予其战斗灵魂</p>
        </div>
      </div>
      <input ref="fileInput" type="file" accept="image/*" capture="environment" hidden @change="onFileChange" />

      <button
        v-if="selectedFile"
        class="awaken-btn"
        :class="{ loading: loading }"
        :disabled="loading"
        @click="doAwaken"
      >
        <div v-if="loading" class="btn-loading">
          <div class="btn-spinner"></div>
          <span>AI 正在唤醒灵魂...</span>
        </div>
        <div v-else class="btn-content">
          <span class="btn-icon">⚡</span>
          <span>开始觉醒</span>
        </div>
      </button>
    </div>

    <!-- Result phase -->
    <div v-else class="result-phase">
      <div class="awaken-result">
        <!-- Card reveal -->
        <div class="card-reveal">
          <div class="reveal-glow"></div>
          <div class="reveal-inner">
            <div class="card-rank">S</div>
            <h2 class="card-title">{{ result.card_name }}</h2>
            <p class="card-persona">{{ result.persona }}</p>
          </div>
        </div>

        <!-- Skills section -->
        <div class="skills-panel">
          <div class="panel-header">
            <span class="panel-icon">⚔️</span>
            <span class="panel-label">战斗技能</span>
          </div>
          <div class="skills-list">
            <div v-for="skill in result.skills" :key="skill.name" class="skill-item">
              <span class="skill-name">{{ skill.name }}</span>
              <span class="skill-desc">{{ skill.description }}</span>
            </div>
          </div>
        </div>

        <!-- Trash talk style -->
        <div class="style-panel">
          <div class="panel-header">
            <span class="panel-icon">💬</span>
            <span class="panel-label">垃圾话风格</span>
          </div>
          <div class="style-text">{{ result.trash_talk_style }}</div>
        </div>

        <!-- Success action -->
        <button class="success-btn" @click="$router.push('/')">
          <span class="btn-icon">✨</span>
          <span>觉醒成功！返回卡组</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { awakenCard, type AwakenResponse } from '../api'
import { showToast } from 'vant'

const fileInput = ref<HTMLInputElement>()
const selectedFile = ref<File | null>(null)
const previewUrl = ref('')
const loading = ref(false)
const result = ref<AwakenResponse['data'] | null>(null)

function triggerUpload() {
  fileInput.value?.click()
}

function onFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    selectedFile.value = file
    previewUrl.value = URL.createObjectURL(file)
  }
}

async function doAwaken() {
  if (!selectedFile.value) return
  loading.value = true
  try {
    const res = await awakenCard(selectedFile.value)
    if (res.code === 0) {
      result.value = res.data
    } else {
      showToast(res.msg || '觉醒失败')
    }
  } catch (err: any) {
    showToast(err.message || '网络错误')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.awaken-view {
  min-height: 100vh;
  background: var(--bg-deep);
}

/* Header */
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px;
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

.header-spacer {
  width: 36px;
}

/* Upload Phase */
.upload-phase {
  padding: 0 20px 24px;
}

.upload-card {
  width: 100%;
  aspect-ratio: 3/4;
  border-radius: 20px;
  border: 2px dashed var(--border-glow);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 24px;
  overflow: hidden;
  cursor: pointer;
  transition: border-color 0.3s;
  position: relative;
}

.upload-card:active {
  border-color: var(--primary);
}

.preview-container {
  position: absolute;
  inset: 0;
}

.preview-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.preview-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  padding-bottom: 20px;
  background: linear-gradient(transparent 60%, rgba(0,0,0,0.7));
}

.preview-overlay span {
  font-size: 13px;
  color: rgba(255,255,255,0.8);
  background: rgba(0,0,0,0.4);
  padding: 4px 12px;
  border-radius: 20px;
}

.upload-placeholder {
  text-align: center;
  padding: 20px;
}

.upload-icon-ring {
  width: 72px;
  height: 72px;
  margin: 0 auto 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 2px solid var(--border-glow);
  border-radius: 50%;
  color: var(--primary-light);
}

.upload-icon-ring svg {
  width: 32px;
  height: 32px;
}

.upload-title {
  font-size: 18px;
  font-weight: 700;
  color: var(--text);
  margin-bottom: 8px;
}

.upload-desc {
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.6;
}

/* Awaken button */
.awaken-btn {
  width: 100%;
  padding: 16px;
  border: none;
  border-radius: 14px;
  font-size: 16px;
  font-weight: 700;
  cursor: pointer;
  font-family: inherit;
  background: linear-gradient(135deg, #8b5cf6, #7c3aed);
  color: #fff;
  box-shadow: 0 4px 20px rgba(139, 92, 246, 0.4);
  transition: all 0.3s;
}

.awaken-btn:active:not(:disabled) {
  transform: scale(0.97);
}

.awaken-btn:disabled {
  opacity: 0.8;
  cursor: wait;
}

.awaken-btn.loading {
  background: var(--bg-panel);
  box-shadow: none;
  border: 1px solid var(--border-glow);
}

.btn-content, .btn-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.btn-icon {
  font-size: 20px;
}

.btn-spinner {
  width: 18px;
  height: 18px;
  border: 2px solid transparent;
  border-top-color: var(--primary-light);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.btn-loading span {
  color: var(--text-dim);
}

/* Result Phase */
.result-phase {
  padding: 0 20px 24px;
}

.awaken-result {
  animation: reveal-in 0.6s ease-out;
}

@keyframes reveal-in {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

/* Card reveal */
.card-reveal {
  position: relative;
  text-align: center;
  padding: 32px 24px;
  margin-bottom: 20px;
  border-radius: 20px;
  overflow: hidden;
}

.reveal-glow {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, rgba(139, 92, 246, 0.15), rgba(244, 63, 94, 0.1), rgba(251, 191, 36, 0.1));
  border: 1px solid rgba(139, 92, 246, 0.25);
  border-radius: 20px;
}

.reveal-inner {
  position: relative;
  z-index: 1;
}

.card-rank {
  display: inline-block;
  font-family: 'Orbitron', monospace;
  font-size: 14px;
  font-weight: 800;
  color: var(--gold);
  background: rgba(251, 191, 36, 0.15);
  border: 1px solid rgba(251, 191, 36, 0.3);
  padding: 2px 10px;
  border-radius: 6px;
  margin-bottom: 12px;
}

.card-title {
  font-size: 24px;
  font-weight: 900;
  color: #fff;
  margin-bottom: 8px;
}

.card-persona {
  font-size: 14px;
  color: var(--text-dim);
  line-height: 1.5;
}

/* Skills panel */
.skills-panel, .style-panel {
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

.panel-icon {
  font-size: 16px;
}

.panel-label {
  font-size: 13px;
  font-weight: 700;
  color: var(--text-dim);
  text-transform: uppercase;
  letter-spacing: 1px;
}

.skills-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.skill-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px 12px;
  background: rgba(139, 92, 246, 0.06);
  border-radius: 8px;
  border-left: 2px solid var(--primary);
}

.skill-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--primary-light);
}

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

/* Success button */
.success-btn {
  width: 100%;
  margin-top: 20px;
  padding: 16px;
  border: none;
  border-radius: 14px;
  font-size: 16px;
  font-weight: 700;
  cursor: pointer;
  font-family: inherit;
  background: linear-gradient(135deg, #10b981, #059669);
  color: #fff;
  box-shadow: 0 4px 20px rgba(16, 185, 129, 0.3);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  transition: transform 0.2s;
}

.success-btn:active {
  transform: scale(0.97);
}
</style>
