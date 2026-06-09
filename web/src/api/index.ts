import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 120000,
})

export interface Skill {
  name: string
  description: string
  power?: number
  element?: string
}

export interface AwakenResponse {
  code: number
  msg: string
  data: {
    user_card_id: string
    card_id: string
    card_name: string
    recognized_from_image: boolean
    persona: string
    skills: Skill[]
    trash_talk_style: string
    score: number
  }
}

export interface UserCard {
  id: string
  user_id: string
  card_id: string
  card_name: string
  persona: string
  skills: Skill[]
  defense_skills?: Skill[]
  trash_talk_style: string
  image_url: string
  score: number
  element: string
  awakened_at: string
}

export interface RoundReport {
  round: number
  attacker: string
  action: string
  trash_talk: string
  damage: number
  defense?: string
  defense_talk?: string
  final_damage: number
  attacker_hp: number
  defender_hp: number
  skill_element?: string
  element_advantage?: string
}

export interface EasterEgg {
  type: string
  title: string
  description: string
  bonus_score: number
  effect: string
}

export interface BattleCardBrief {
  id: string
  name: string
  hp: number
  image_url: string
  score: number
  element: string
}

export interface BattleResponse {
  code: number
  msg: string
  data: {
    battle_id: string
    my_card: BattleCardBrief
    opponent_card: BattleCardBrief
    reports: RoundReport[]
    winner: string
    score_change: number
    easter_egg?: EasterEgg
  }
}

const USER_ID = 'user_001'

export function getUserId(): string {
  return USER_ID
}

export async function awakenCard(image: File, cardId?: string): Promise<AwakenResponse> {
  const form = new FormData()
  form.append('user_id', USER_ID)
  form.append('image', image)
  if (cardId) form.append('card_id', cardId)
  const { data } = await api.post('/card/awaken', form)
  return data
}

export async function listCards(): Promise<{ code: number; data: { cards: UserCard[] } }> {
  const { data } = await api.get('/card/list', { params: { user_id: USER_ID } })
  return data
}

export async function startBattle(userCardId: string): Promise<BattleResponse> {
  const { data } = await api.post('/battle/match', {
    user_id: USER_ID,
    user_card_id: userCardId,
  })
  return data
}

export async function getBattleHistory(page = 1, size = 20) {
  const { data } = await api.get('/battle/history', {
    params: { user_id: USER_ID, page, size },
  })
  return data
}

export interface CardDetail {
  card: UserCard
  battle_stats: {
    total_battles: number
    wins: number
    losses: number
    win_rate: number
  }
}

export async function getCardDetail(cardId: string): Promise<{ code: number; data: CardDetail }> {
  const { data } = await api.get('/card/detail', { params: { card_id: cardId } })
  return data
}
