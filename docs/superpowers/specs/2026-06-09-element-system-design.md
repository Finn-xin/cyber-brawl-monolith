# 赛博五行属性系统 & 技能数值化设计

## 概述

为赛博乱斗（Cyber Brawl）增加属性相克体系和技能数值化系统，使对战从纯 AI 叙事升级为**公式驱动 + AI 叙事**的混合模式。

**核心目标：**
- 技能拥有具体的攻击力/防御力数值
- 卡牌拥有五行属性，属性间存在克制关系
- 伤害由公式计算基础值，AI 在 ±15% 范围内微调并生成战斗叙事
- 属性克制在前端有明确视觉反馈

## 赛博五行属性体系

用赛博朋克风格重新包装传统五行：

| 五行 | 赛博属性 | 代码 | 图标 | 主色 |
|------|---------|------|------|------|
| 金 | 电磁 | `emp` | ⚡ | #3b82f6 (蓝) |
| 木 | 生化 | `bio` | 🧬 | #22c55e (绿) |
| 水 | 量子 | `qtm` | 🌀 | #a855f7 (紫) |
| 火 | 机械 | `mech` | ⚙️ | #f59e0b (橙) |
| 土 | 暗能 | `dark` | 🔮 | #ef4444 (红) |

### 克制链

```
EMP(电磁) → BIO(生化) → DARK(暗能) → MECH(机械) → QTM(量子) → EMP(电磁)
```

即：电磁克生化，生化克暗能，暗能克机械，机械克量子，量子克电磁。

### 克制系数

| 关系 | 系数 | 说明 |
|------|------|------|
| 克制 | 1.5 | 攻方技能属性克制防方卡牌属性 |
| 被克 | 0.7 | 攻方技能属性被防方卡牌属性克制 |
| 中性 | 1.0 | 无克制关系 |

**注意：** 克制判定基于**攻击技能的属性** vs **防御方卡牌的主属性**，而非双方卡牌主属性。这允许跨属性技能形成策略多样性。

## 数据模型变更

### Skill 结构体

```go
type Skill struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    Power       int    `json:"power"`   // 攻击技能: 40-100 (威力), 防御技能: 15-40 (减伤)
    Element     string `json:"element"` // emp | bio | qtm | mech | dark
}
```

- 攻击技能和防御技能复用同一结构体
- `Power` 在攻击技能中表示伤害威力，在防御技能中表示减伤值
- `Element` 为技能的属性标签

### UserCard 增加字段

```go
type UserCard struct {
    // ...existing fields...
    Element string `json:"element"` // 卡牌主属性: emp | bio | qtm | mech | dark
}
```

### 前端类型同步

```typescript
export interface Skill {
  name: string
  description: string
  power: number
  element: string // 'emp' | 'bio' | 'qtm' | 'mech' | 'dark'
}

export interface UserCard {
  // ...existing...
  element: string
}
```

### SQLite Schema 变更

`user_cards` 表增加 `element TEXT DEFAULT ''` 列。

`skills` 和 `defense_skills` 字段已经是 JSON 存储，无需 schema 变更，只需代码侧确保新字段序列化/反序列化。

## 伤害计算公式

### 每回合流程

```
输入: attacker (UserCard), defender (UserCard), round_number
输出: DamagePreset { skill, base_damage, min_damage, max_damage, is_defense, defense_skill }

1. attack_skill = attacker.Skills 中随机选一个
2. base_damage = attack_skill.Power
3. element_mult = GetElementMultiplier(attack_skill.Element, defender.Element)
4. adjusted = round(base_damage * element_mult)

5. is_defense = random() < 0.4  // 40% 触发防御
6. if is_defense:
     defense_skill = defender.DefenseSkills 中随机选一个
     shield = defense_skill.Power
     adjusted = max(5, adjusted - shield)

7. min_damage = round(adjusted * 0.85)
8. max_damage = round(adjusted * 1.15)
9. 钳制: min_damage >= 5, max_damage <= 55
```

### 后端预算传递

每场战斗开始前，后端预算所有可能的回合伤害范围，生成 `[]RoundPreset`，作为 prompt 约束传给 AI：

```go
type RoundPreset struct {
    Round         int    `json:"round"`
    AttackerName  string `json:"attacker_name"`
    SkillName     string `json:"skill_name"`
    SkillElement  string `json:"skill_element"`
    MinDamage     int    `json:"min_damage"`
    MaxDamage     int    `json:"max_damage"`
    IsDefense     bool   `json:"is_defense"`
    DefenseSkill  string `json:"defense_skill,omitempty"`
    DefenseShield int    `json:"defense_shield,omitempty"`
}
```

### 后端校验

AI 返回结果后，后端验证每回合 `damage` 是否在 `[min_damage, max_damage]` 范围内：
- 如果超出范围，修正为最近的边界值
- `final_damage` = `damage - shield`（如有防御），最低 5
- HP 追踪和死亡裁剪逻辑不变

## AI Prompt 变更

### 唤醒 Prompt (card_recognize.md)

**新增输出字段：**

```json
{
  "card_name": "...",
  "element": "emp",
  "persona": "...",
  "skills": [
    {"name": "闪电链", "description": "释放连锁闪电", "power": 75, "element": "emp"},
    {"name": "电磁脉冲", "description": "EMP爆发", "power": 80, "element": "emp"},
    {"name": "暗物质弹", "description": "暗能聚合攻击", "power": 65, "element": "dark"}
  ],
  "defense_skills": [
    {"name": "量子护盾", "description": "量子态防御", "power": 30, "element": "qtm"},
    {"name": "电弧壁垒", "description": "电弧偏转", "power": 25, "element": "emp"}
  ],
  "trash_talk_style": "..."
}
```

**约束规则（传给 AI）：**
- `element`: 根据角色背景/能力特征判定，5选1
- 3个攻击技能 power 总和在 180-240 之间
- 2个防御技能 power 总和在 50-70 之间
- 至少1个攻击技能的 element 与卡牌主 element 一致
- 技能可以有跨属性技能（丰富策略性）

### 战斗 Prompt (battle_engine.md)

**新增传入信息：**

```
## 属性信息
- Card A 主属性: EMP (电磁) ⚡
- Card B 主属性: BIO (生化) 🧬
- 克制关系: Card A 的电磁属性技能克制 Card B (伤害x1.5)

## 回合预算
Round 1: 攻击者=A, 技能=闪电链(EMP), 伤害范围=[85, 115], 无防御
Round 2: 攻击者=B, 技能=孢子弹(BIO), 伤害范围=[32, 43], 防御=量子护盾(减伤30)
...
```

**新增约束：**
- damage 字段必须在给定回合的 [min, max] 范围内
- 属性克制时叙事中要体现属性优势（如"电磁脉冲轻松穿透了生化护甲"）
- 被克制时叙事中体现劣势（如"生化攻击对电磁体系效果减弱"）
- final_damage = damage - defense_shield（如有防御），最低5

## 前端展示

### 卡牌列表 & 详情页

- 卡牌名旁显示属性图标和颜色小标签（如 "⚡EMP"）
- 技能列表每行显示: `图标 技能名 PWR:数值`
- 卡牌详情页展示属性克制说明

### 对战 Intro 阶段

- 双方卡牌下方显示属性标签
- 如果存在克制关系，中央显示克制提示动画:
  - "⚡ → 🧬 属性克制！" (攻方克制)
  - "🧬 → ⚡ 属性劣势..." (攻方被克)

### 战斗回合展示

- BattleRound 组件中，技能名旁显示属性图标
- 属性克制攻击：伤害数字用金色高亮 + "▲" 标记
- 属性被克攻击：伤害数字灰色 + "▼" 标记
- 中性攻击：正常白色无标记

### RoundReport 扩展

```typescript
export interface RoundReport {
  // ...existing...
  skill_element: string      // 本回合使用技能的属性
  element_advantage: string  // 'advantage' | 'disadvantage' | 'neutral'
}
```

## 已有数据迁移

### 迁移策略

1. SQLite schema: ALTER TABLE user_cards ADD COLUMN element TEXT DEFAULT ''
2. 编写迁移脚本 `cmd/migrate/main.go`:
   - 遍历所有 element 为空的 UserCard
   - 对每张卡调用 AI（发送卡名+persona），让 AI 补全 element 和技能的 power/element
   - 批量更新数据库
3. 兼容性: 对战时如果任一方 element 为空，element_multiplier 固定为 1.0

### 迁移 Prompt

```
给定卡牌信息，为其分配赛博属性和技能数值:
- 卡牌: {card_name}
- 人设: {persona}
- 当前技能: {skills json}

请输出:
- element: 从 emp/bio/qtm/mech/dark 中选最匹配的
- skills: 为每个技能补充 power (40-100) 和 element
- defense_skills: 为每个技能补充 power (15-40) 和 element
```

## 不变的部分

- 匹配机制（Redis 积分匹配）不变
- Easter Egg 系统不变（属性克制可触发 type_advantage 彩蛋，逻辑已有）
- 积分加减规则不变
- 战斗 HP 起始值 100 不变
- 前端特效系统（particles, effects, sound）不变

## 风险和边界

- AI 可能不严格遵守伤害预算范围 → 后端硬修正兜底
- 迁移时 AI 调用量可能较大 → 增加 rate limiting + 断点续传
- 属性相克 1.5 倍可能导致翻盘率过低 → 可通过配置文件调整系数，后续根据数据微调
