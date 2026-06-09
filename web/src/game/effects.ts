import gsap from 'gsap'

// Screen shake effect
export function screenShake(intensity: 'light' | 'normal' | 'heavy' = 'normal') {
  const el = document.querySelector('.battle-view') || document.body
  const config = {
    light: { x: 2, y: 1, duration: 0.2, count: 3 },
    normal: { x: 5, y: 3, duration: 0.3, count: 5 },
    heavy: { x: 10, y: 6, duration: 0.4, count: 7 },
  }[intensity]

  const tl = gsap.timeline()
  for (let i = 0; i < config.count; i++) {
    tl.to(el, {
      x: (Math.random() - 0.5) * config.x * 2,
      y: (Math.random() - 0.5) * config.y * 2,
      duration: config.duration / config.count,
      ease: 'power2.out',
    })
  }
  tl.to(el, { x: 0, y: 0, duration: 0.1, ease: 'elastic.out(1, 0.5)' })
  return tl
}

// Flash the screen white/red on impact
export function screenFlash(color: string = 'rgba(255,255,255,0.3)') {
  const flash = document.createElement('div')
  flash.style.cssText = `
    position: fixed;
    inset: 0;
    background: ${color};
    pointer-events: none;
    z-index: 9999;
  `
  document.body.appendChild(flash)
  gsap.to(flash, {
    opacity: 0,
    duration: 0.3,
    ease: 'power2.out',
    onComplete: () => flash.remove(),
  })
}

// Damage number popup animation
export function showDamageNumber(
  container: HTMLElement,
  damage: number,
  isCritical: boolean,
  x: number,
  y: number
) {
  const el = document.createElement('div')
  el.className = 'damage-number' + (isCritical ? ' critical' : '')
  el.textContent = `-${damage}`
  el.style.cssText = `
    position: absolute;
    left: ${x}px;
    top: ${y}px;
    font-family: 'Orbitron', monospace;
    font-weight: 900;
    font-size: ${isCritical ? '32px' : '22px'};
    color: ${isCritical ? '#ff2d55' : '#fff'};
    text-shadow: ${isCritical
      ? '0 0 10px #ff2d55, 0 0 20px #ff2d55, 0 2px 4px rgba(0,0,0,0.8)'
      : '0 2px 4px rgba(0,0,0,0.8)'};
    pointer-events: none;
    z-index: 100;
    white-space: nowrap;
  `
  container.appendChild(el)

  const tl = gsap.timeline({
    onComplete: () => el.remove(),
  })

  if (isCritical) {
    // Critical: bounce + scale up + shake
    tl.fromTo(el,
      { scale: 0.3, opacity: 0 },
      { scale: 1.5, opacity: 1, duration: 0.15, ease: 'back.out(3)' }
    )
    .to(el, { scale: 1, duration: 0.1, ease: 'power2.in' })
    .to(el, { y: -60, opacity: 0, duration: 0.8, ease: 'power2.out' }, '+=0.3')
  } else {
    // Normal: float up + fade
    tl.fromTo(el,
      { y: 0, opacity: 0, scale: 0.5 },
      { y: -20, opacity: 1, scale: 1, duration: 0.2, ease: 'back.out(2)' }
    )
    .to(el, { y: -50, opacity: 0, duration: 0.6, ease: 'power2.out' }, '+=0.2')
  }

  return tl
}

// HP bar decrease animation with color flash
export function animateHpDecrease(hpBarEl: HTMLElement, isMine: boolean) {
  gsap.fromTo(hpBarEl,
    { filter: 'brightness(2)' },
    { filter: 'brightness(1)', duration: 0.3, ease: 'power2.out' }
  )
}

// Attacker highlight animation
export function highlightAttacker(el: HTMLElement) {
  return gsap.timeline()
    .to(el, { scale: 1.05, duration: 0.15, ease: 'power2.out' })
    .to(el, { scale: 1, duration: 0.1, ease: 'power2.in' })
}

// Victory celebration animation
export function victoryAnimation(resultCard: HTMLElement) {
  return gsap.timeline()
    .fromTo(resultCard,
      { scale: 0.5, rotation: -5, opacity: 0 },
      { scale: 1, rotation: 0, opacity: 1, duration: 0.5, ease: 'back.out(2)' }
    )
    .to(resultCard, {
      boxShadow: '0 0 60px rgba(16, 185, 129, 0.4)',
      duration: 0.3,
      yoyo: true,
      repeat: 2,
    })
}

// Defeat animation
export function defeatAnimation(resultCard: HTMLElement) {
  return gsap.timeline()
    .fromTo(resultCard,
      { scale: 0.8, y: 30, opacity: 0 },
      { scale: 1, y: 0, opacity: 1, duration: 0.4, ease: 'power3.out' }
    )
}

// Skill name entrance animation
export function skillNameEntrance(el: HTMLElement) {
  return gsap.fromTo(el,
    { x: -30, opacity: 0, scale: 0.8 },
    { x: 0, opacity: 1, scale: 1, duration: 0.3, ease: 'back.out(2)' }
  )
}

// Trash talk typewriter effect
export function typewriterEffect(el: HTMLElement, text: string, speed = 40): Promise<void> {
  return new Promise((resolve) => {
    el.textContent = ''
    let i = 0
    const timer = setInterval(() => {
      el.textContent += text[i]
      i++
      if (i >= text.length) {
        clearInterval(timer)
        resolve()
      }
    }, speed)
  })
}

// Vibration feedback (mobile)
export function vibrate(pattern: number | number[]) {
  if (navigator.vibrate) {
    navigator.vibrate(pattern)
  }
}

// Low HP warning pulse on the whole screen
export function lowHpPulse(enable: boolean) {
  const existing = document.querySelector('.low-hp-vignette')
  if (!enable) {
    if (existing) {
      gsap.to(existing, { opacity: 0, duration: 0.3, onComplete: () => existing.remove() })
    }
    return
  }
  if (existing) return

  const vignette = document.createElement('div')
  vignette.className = 'low-hp-vignette'
  vignette.style.cssText = `
    position: fixed;
    inset: 0;
    pointer-events: none;
    z-index: 50;
    box-shadow: inset 0 0 80px rgba(244, 63, 94, 0.4);
    opacity: 0;
  `
  document.body.appendChild(vignette)

  gsap.to(vignette, {
    opacity: 1,
    duration: 0.5,
    ease: 'power2.out',
  })
  gsap.to(vignette, {
    boxShadow: 'inset 0 0 120px rgba(244, 63, 94, 0.6)',
    duration: 1,
    yoyo: true,
    repeat: -1,
    ease: 'sine.inOut',
  })
}
