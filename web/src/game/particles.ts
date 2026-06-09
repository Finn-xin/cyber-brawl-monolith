import confetti from 'canvas-confetti'

// Impact sparks at a specific position
export function impactSparks(x: number, y: number, count = 10, color = '#fbbf24') {
  const canvas = getOrCreateCanvas()
  const ctx = canvas.getContext('2d')!
  const particles: Particle[] = []

  for (let i = 0; i < count; i++) {
    const angle = (Math.PI * 2 * i) / count + (Math.random() - 0.5) * 0.5
    const speed = 2 + Math.random() * 4
    particles.push({
      x,
      y,
      vx: Math.cos(angle) * speed,
      vy: Math.sin(angle) * speed,
      life: 1,
      decay: 0.02 + Math.random() * 0.02,
      size: 2 + Math.random() * 3,
      color,
    })
  }

  animateParticles(canvas, ctx, particles)
}

// Critical hit explosion
export function criticalExplosion(x: number, y: number) {
  const canvas = getOrCreateCanvas()
  const ctx = canvas.getContext('2d')!
  const particles: Particle[] = []
  const colors = ['#ff2d55', '#ff6b35', '#fbbf24', '#fff']

  for (let i = 0; i < 25; i++) {
    const angle = Math.random() * Math.PI * 2
    const speed = 3 + Math.random() * 6
    particles.push({
      x,
      y,
      vx: Math.cos(angle) * speed,
      vy: Math.sin(angle) * speed - 2,
      life: 1,
      decay: 0.015 + Math.random() * 0.015,
      size: 3 + Math.random() * 4,
      color: colors[Math.floor(Math.random() * colors.length)],
    })
  }

  animateParticles(canvas, ctx, particles)
}

// Victory confetti burst
export function victoryConfetti() {
  // Left side
  confetti({
    particleCount: 60,
    angle: 60,
    spread: 55,
    origin: { x: 0, y: 0.7 },
    colors: ['#10b981', '#06b6d4', '#fbbf24', '#8b5cf6'],
  })
  // Right side
  confetti({
    particleCount: 60,
    angle: 120,
    spread: 55,
    origin: { x: 1, y: 0.7 },
    colors: ['#10b981', '#06b6d4', '#fbbf24', '#8b5cf6'],
  })
  // Center burst with delay
  setTimeout(() => {
    confetti({
      particleCount: 80,
      spread: 100,
      origin: { x: 0.5, y: 0.5 },
      colors: ['#10b981', '#06b6d4', '#fbbf24', '#fff'],
      gravity: 0.8,
    })
  }, 300)
}

// Easter egg rainbow spiral
export function easterEggEffect() {
  const duration = 2000
  const end = Date.now() + duration
  const colors = ['#ff2d55', '#fbbf24', '#10b981', '#06b6d4', '#8b5cf6']

  const frame = () => {
    confetti({
      particleCount: 3,
      angle: 60 + Math.random() * 60,
      spread: 30,
      origin: { x: Math.random(), y: Math.random() * 0.6 },
      colors: [colors[Math.floor(Math.random() * colors.length)]],
      gravity: 0.6,
      scalar: 0.8,
    })

    if (Date.now() < end) {
      requestAnimationFrame(frame)
    }
  }
  frame()
}

// Defense shield flash
export function defenseFlash(x: number, y: number) {
  const canvas = getOrCreateCanvas()
  const ctx = canvas.getContext('2d')!

  let opacity = 0.8
  const animate = () => {
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    ctx.beginPath()
    ctx.arc(x, y, 40, 0, Math.PI * 2)
    ctx.fillStyle = `rgba(6, 182, 212, ${opacity})`
    ctx.fill()
    ctx.strokeStyle = `rgba(6, 182, 212, ${opacity})`
    ctx.lineWidth = 2
    ctx.stroke()

    opacity -= 0.05
    if (opacity > 0) {
      requestAnimationFrame(animate)
    } else {
      ctx.clearRect(0, 0, canvas.width, canvas.height)
    }
  }
  animate()
}

// --- Internal helpers ---

interface Particle {
  x: number
  y: number
  vx: number
  vy: number
  life: number
  decay: number
  size: number
  color: string
}

function getOrCreateCanvas(): HTMLCanvasElement {
  let canvas = document.getElementById('particle-canvas') as HTMLCanvasElement
  if (!canvas) {
    canvas = document.createElement('canvas')
    canvas.id = 'particle-canvas'
    canvas.style.cssText = `
      position: fixed;
      inset: 0;
      width: 100%;
      height: 100%;
      pointer-events: none;
      z-index: 200;
    `
    canvas.width = window.innerWidth
    canvas.height = window.innerHeight
    document.body.appendChild(canvas)

    window.addEventListener('resize', () => {
      canvas.width = window.innerWidth
      canvas.height = window.innerHeight
    })
  }
  return canvas
}

function animateParticles(canvas: HTMLCanvasElement, ctx: CanvasRenderingContext2D, particles: Particle[]) {
  const animate = () => {
    ctx.clearRect(0, 0, canvas.width, canvas.height)

    let alive = false
    for (const p of particles) {
      if (p.life <= 0) continue
      alive = true

      p.x += p.vx
      p.y += p.vy
      p.vy += 0.15 // gravity
      p.vx *= 0.98 // friction
      p.life -= p.decay

      ctx.globalAlpha = p.life
      ctx.beginPath()
      ctx.arc(p.x, p.y, p.size * p.life, 0, Math.PI * 2)
      ctx.fillStyle = p.color
      ctx.fill()
    }
    ctx.globalAlpha = 1

    if (alive) {
      requestAnimationFrame(animate)
    } else {
      ctx.clearRect(0, 0, canvas.width, canvas.height)
    }
  }
  animate()
}
