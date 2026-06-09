// web/src/game/elements.ts

export type ElementCode = 'emp' | 'bio' | 'qtm' | 'mech' | 'dark'

export interface ElementInfo {
  code: ElementCode
  name: string
  icon: string
  color: string
}

export const ELEMENTS: Record<ElementCode, ElementInfo> = {
  emp:  { code: 'emp',  name: '电磁', icon: '⚡', color: '#3b82f6' },
  bio:  { code: 'bio',  name: '生化', icon: '🧬', color: '#22c55e' },
  qtm:  { code: 'qtm',  name: '量子', icon: '🌀', color: '#a855f7' },
  mech: { code: 'mech', name: '机械', icon: '⚙️', color: '#f59e0b' },
  dark: { code: 'dark', name: '暗能', icon: '🔮', color: '#ef4444' },
}

// Advantage chain: EMP→BIO→DARK→MECH→QTM→EMP
export const ADVANTAGE: Record<ElementCode, ElementCode> = {
  emp: 'bio',
  bio: 'dark',
  dark: 'mech',
  mech: 'qtm',
  qtm: 'emp',
}

export function getElementInfo(code: string): ElementInfo | null {
  return ELEMENTS[code as ElementCode] || null
}

export function getAdvantageType(attackElement: string, defenderElement: string): 'advantage' | 'disadvantage' | 'neutral' {
  if (!attackElement || !defenderElement) return 'neutral'
  if (ADVANTAGE[attackElement as ElementCode] === defenderElement) return 'advantage'
  if (ADVANTAGE[defenderElement as ElementCode] === attackElement) return 'disadvantage'
  return 'neutral'
}
