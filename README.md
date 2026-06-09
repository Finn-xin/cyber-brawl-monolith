# Cyber Brawl / 赛博乱斗

[English](#english) | [中文](#中文)

---

## English

### What is Cyber Brawl?

Cyber Brawl is an AI-powered card battle game where physical collectibles (trading cards, blind box figures, toys) come to life through photo recognition. Snap a photo of your figure, and the AI "awakens" it with a unique battle persona, elemental attributes, attack skills, and trash-talk style. Then pit your cards against others in automated battles filled with narrative flair.

### Features

- **AI Card Awakening** — Upload a photo of any card/figure/toy. The AI identifies it and generates a full battle persona with skills, element, and personality.
- **Automated Battle System** — Cards fight automatically with phased round reveals: attack, trash talk, damage, defense.
- **Cyber Five-Element System** — EMP, BIO, DARK, MECH, QTM — a rock-paper-scissors advantage chain that adds strategic depth.
- **Formula + AI Hybrid Damage** — Base damage is calculated deterministically; AI generates the narrative within those constraints.
- **Score-Based Matchmaking** — ELO-like scoring ensures fair fights between similarly-ranked cards.
- **Battle History & Replay** — Review past battles with full round-by-round playback.

### Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.24, SQLite, Redis |
| AI/LLM | CloudWeGo Eino, OpenAI-compatible API |
| Frontend | Vue 3, TypeScript, Vite |
| Deployment | Docker, Docker Compose |

### Project Structure

```
cyber-brawl-monolith/
├── cmd/server/          # Application entry point
├── cmd/migrate_elements/# Element migration tool for legacy cards
├── internal/
│   ├── config/          # YAML config loader
│   ├── damage/          # Damage preset calculator
│   ├── element/         # Five-element advantage system
│   ├── engine/          # AI pipeline (awaken + battle)
│   ├── model/           # Data models
│   ├── server/          # HTTP handlers & router
│   ├── service/         # Business logic
│   └── store/           # SQLite & Redis storage
├── assets/
│   ├── core_prompts/    # AI prompt templates
│   └── card_skills/     # Preset character skill files
├── web/                 # Vue 3 frontend
│   ├── src/api/         # API client & types
│   ├── src/components/  # Reusable components
│   ├── src/game/        # Game logic (elements, effects)
│   └── src/views/       # Page views
├── config.yaml.example  # Config template (copy to config.yaml)
├── Dockerfile
└── docker-compose.yml
```

### Quick Start

#### Prerequisites

- Go 1.24+
- Node.js 18+
- An OpenAI-compatible LLM API key

#### Setup

```bash
# Clone
git clone https://github.com/Finn-xin/cyber-brawl-monolith.git
cd cyber-brawl-monolith

# Configure
cp config.yaml.example config.yaml
# Edit config.yaml — fill in your API key and base_url

# Backend
mkdir -p data uploads
go run ./cmd/server

# Frontend (in another terminal)
cd web
npm install
npm run dev
```

Open `http://localhost:5173` in your browser.

#### Docker

```bash
docker compose up --build
```

### Element System

The five cyber elements form an advantage chain:

```
EMP(Electromagnetic) → BIO(Biochemical) → DARK(Dark Energy) → MECH(Mechanical) → QTM(Quantum) → EMP
```

- Advantage: 1.3x damage multiplier
- Disadvantage: 0.8x damage multiplier
- Neutral: 1.0x

### API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/card/awaken` | Upload photo to awaken a card |
| GET | `/api/v1/cards` | List user's cards |
| GET | `/api/v1/card/detail` | Get card detail with battle stats |
| POST | `/api/v1/battle/start` | Start a battle |
| GET | `/api/v1/battle/history` | Get battle history |

### License

MIT

---

## 中文

### 赛博乱斗是什么？

赛博乱斗是一款 AI 驱动的卡牌对战游戏。将你的实体卡牌、盲盒手办、玩具拍照上传，AI 会为其"唤醒灵魂"——生成独特的战斗人设、属性、攻击技能和垃圾话风格。然后让你的卡牌与其他玩家的卡牌进行自动对战，体验充满叙事感的战斗过程。

### 核心玩法

- **AI 唤醒灵魂** — 拍照上传任意卡牌/手办/玩具，AI 自动识别并生成完整战斗人设（技能、属性、性格）
- **自动对战系统** — 卡牌自动战斗，分阶段展示：攻击 → 垃圾话 → 伤害 → 防御
- **赛博五行系统** — 电磁(EMP)、生化(BIO)、暗能(DARK)、机械(MECH)、量子(QTM) 五行相克
- **公式+AI 混合伤害** — 基础伤害由公式计算，AI 在约束范围内生成战斗叙事
- **积分匹配对战** — 类 ELO 积分系统，确保公平对战
- **战斗历史回放** — 支持逐回合回放历史对战

### 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.24, SQLite, Redis |
| AI/LLM | CloudWeGo Eino, OpenAI 兼容 API |
| 前端 | Vue 3, TypeScript, Vite |
| 部署 | Docker, Docker Compose |

### 快速开始

#### 环境要求

- Go 1.24+
- Node.js 18+
- 一个 OpenAI 兼容的 LLM API Key

#### 启动步骤

```bash
# 克隆项目
git clone https://github.com/Finn-xin/cyber-brawl-monolith.git
cd cyber-brawl-monolith

# 配置
cp config.yaml.example config.yaml
# 编辑 config.yaml，填入你的 API Key 和 base_url

# 启动后端
mkdir -p data uploads
go run ./cmd/server

# 启动前端（另开终端）
cd web
npm install
npm run dev
```

浏览器访问 `http://localhost:5173`。

#### Docker 部署

```bash
docker compose up --build
```

### 属性克制体系

五种赛博属性形成相克链：

```
⚡电磁(EMP) → 🧬生化(BIO) → 🔮暗能(DARK) → ⚙️机械(MECH) → 🌀量子(QTM) → ⚡电磁(EMP)
```

- 克制：伤害 x1.3
- 被克：伤害 x0.8
- 无关：伤害 x1.0

### 项目结构

```
cyber-brawl-monolith/
├── cmd/server/           # 程序入口
├── cmd/migrate_elements/ # 旧卡属性迁移工具
├── internal/
│   ├── config/           # 配置加载
│   ├── damage/           # 伤害预算计算器
│   ├── element/          # 五行属性系统
│   ├── engine/           # AI 流水线（唤醒+战斗）
│   ├── model/            # 数据模型
│   ├── server/           # HTTP 路由与处理器
│   ├── service/          # 业务逻辑
│   └── store/            # SQLite & Redis 存储
├── assets/
│   ├── core_prompts/     # AI 提示词模板
│   └── card_skills/      # 预设角色技能文件
├── web/                  # Vue 3 前端
├── config.yaml.example   # 配置模板
├── Dockerfile
└── docker-compose.yml
```

### 接口列表

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/card/awaken` | 上传照片唤醒卡牌 |
| GET | `/api/v1/cards` | 获取用户卡牌列表 |
| GET | `/api/v1/card/detail` | 获取卡牌详情及战斗数据 |
| POST | `/api/v1/battle/start` | 发起对战 |
| GET | `/api/v1/battle/history` | 获取对战历史 |

### 开源协议

MIT
