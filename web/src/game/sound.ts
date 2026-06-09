import { Howl } from 'howler'

// Sound effect definitions - using synthesized sounds via Web Audio API
// for instant availability without loading external files

let audioCtx: AudioContext | null = null

function getAudioContext(): AudioContext {
  if (!audioCtx) {
    audioCtx = new AudioContext()
  }
  if (audioCtx.state === 'suspended') {
    audioCtx.resume()
  }
  return audioCtx
}

// Synthesize game sounds using Web Audio API oscillators + noise
function playTone(freq: number, duration: number, type: OscillatorType = 'sine', volume = 0.3) {
  const ctx = getAudioContext()
  const osc = ctx.createOscillator()
  const gain = ctx.createGain()
  osc.type = type
  osc.frequency.value = freq
  gain.gain.setValueAtTime(volume, ctx.currentTime)
  gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + duration)
  osc.connect(gain)
  gain.connect(ctx.destination)
  osc.start()
  osc.stop(ctx.currentTime + duration)
}

function playNoise(duration: number, volume = 0.2) {
  const ctx = getAudioContext()
  const bufferSize = ctx.sampleRate * duration
  const buffer = ctx.createBuffer(1, bufferSize, ctx.sampleRate)
  const data = buffer.getChannelData(0)
  for (let i = 0; i < bufferSize; i++) {
    data[i] = Math.random() * 2 - 1
  }
  const source = ctx.createBufferSource()
  source.buffer = buffer
  const gain = ctx.createGain()
  gain.gain.setValueAtTime(volume, ctx.currentTime)
  gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + duration)
  const filter = ctx.createBiquadFilter()
  filter.type = 'highpass'
  filter.frequency.value = 1000
  source.connect(filter)
  filter.connect(gain)
  gain.connect(ctx.destination)
  source.start()
}

export type SoundEffect =
  | 'match_heartbeat'
  | 'match_found'
  | 'attack_hit'
  | 'critical_hit'
  | 'defense_block'
  | 'hp_low'
  | 'victory'
  | 'defeat'
  | 'easter_egg'
  | 'round_start'
  | 'damage_tick'

let muted = false
let heartbeatInterval: number | null = null

export function setMuted(val: boolean) {
  muted = val
  if (val && heartbeatInterval) {
    clearInterval(heartbeatInterval)
    heartbeatInterval = null
  }
}

export function isMuted(): boolean {
  return muted
}

export function playSound(effect: SoundEffect) {
  if (muted) return

  switch (effect) {
    case 'match_heartbeat':
      startHeartbeat()
      break
    case 'match_found':
      // Rising metallic "ding"
      playTone(800, 0.15, 'sine', 0.4)
      setTimeout(() => playTone(1200, 0.2, 'sine', 0.5), 100)
      setTimeout(() => playTone(1600, 0.3, 'sine', 0.4), 200)
      break
    case 'attack_hit':
      // Impact sound: noise burst + low thud
      playNoise(0.1, 0.3)
      playTone(80, 0.15, 'sine', 0.5)
      playTone(150, 0.08, 'square', 0.2)
      break
    case 'critical_hit':
      // Heavy impact: louder noise + bass + metallic ring
      playNoise(0.15, 0.5)
      playTone(60, 0.2, 'sine', 0.6)
      playTone(200, 0.1, 'square', 0.3)
      setTimeout(() => {
        playTone(2000, 0.3, 'sine', 0.2)
        playNoise(0.08, 0.4)
      }, 50)
      break
    case 'defense_block':
      // Metallic clang
      playTone(400, 0.1, 'triangle', 0.3)
      playTone(800, 0.15, 'triangle', 0.2)
      setTimeout(() => playTone(600, 0.1, 'triangle', 0.15), 50)
      break
    case 'hp_low':
      // Warning beep
      playTone(300, 0.1, 'square', 0.2)
      setTimeout(() => playTone(300, 0.1, 'square', 0.2), 200)
      break
    case 'victory':
      // Triumphant fanfare
      playTone(523, 0.2, 'sine', 0.4) // C5
      setTimeout(() => playTone(659, 0.2, 'sine', 0.4), 150) // E5
      setTimeout(() => playTone(784, 0.2, 'sine', 0.4), 300) // G5
      setTimeout(() => playTone(1047, 0.4, 'sine', 0.5), 450) // C6
      break
    case 'defeat':
      // Descending low tones
      playTone(300, 0.3, 'sine', 0.3)
      setTimeout(() => playTone(200, 0.3, 'sine', 0.3), 200)
      setTimeout(() => playTone(100, 0.5, 'sine', 0.4), 400)
      break
    case 'easter_egg':
      // Magical sparkle ascending
      playTone(800, 0.15, 'sine', 0.3)
      setTimeout(() => playTone(1000, 0.15, 'sine', 0.3), 100)
      setTimeout(() => playTone(1200, 0.15, 'sine', 0.3), 200)
      setTimeout(() => playTone(1600, 0.2, 'sine', 0.4), 300)
      setTimeout(() => playTone(2000, 0.3, 'sine', 0.3), 400)
      break
    case 'round_start':
      // Quick whoosh
      playTone(200, 0.05, 'sawtooth', 0.15)
      playTone(400, 0.08, 'sawtooth', 0.1)
      break
    case 'damage_tick':
      // Quick tick for HP decrease
      playTone(1000, 0.03, 'square', 0.15)
      break
  }
}

function startHeartbeat() {
  if (heartbeatInterval) return
  const beat = () => {
    if (muted) return
    playTone(60, 0.15, 'sine', 0.3)
    setTimeout(() => playTone(50, 0.1, 'sine', 0.2), 150)
  }
  beat()
  heartbeatInterval = window.setInterval(beat, 1200)
}

export function stopHeartbeat() {
  if (heartbeatInterval) {
    clearInterval(heartbeatInterval)
    heartbeatInterval = null
  }
}

// Initialize audio on first user interaction
export function initAudio() {
  getAudioContext()
}
