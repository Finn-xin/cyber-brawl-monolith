# 赛博乱斗（Cyber Brawl）MVP 1.0 技术设计文档

## 1. 概述

### 1.1 产品定位

基于 AI Agent 的实体卡牌"赛博唤醒"与挂机对战平台。用户拍照上传实体卡牌，AI 多模态模型自动识别卡牌并生成人设，随后进行 AI 驱动的自动对战。

### 1.2 核心技术选型

| 领域 | 技术方案 |
|------|----------|
| 后端语言 | Go 1.22+ |
| AI 框架 | cloudwego/eino（Graph Pipeline 模式） |
| LLM 接入 | 多 Provider 可插拔（DeepSeek / 智谱 / 通义千问 / OpenAI） |
| 多模态 | Qwen-VL / GPT-4o 等 Vision 模型 |
| 前端 | Vue 3 + Vite + TypeScript（H5 单页应用） |
| UI 框架 | Vant 4（移动端组件库） |
| 数据存储 | SQLite（持久化） + Redis（匹配队列/缓存） |
| 通信 | HTTP API（主路径）+ WebSocket（可选实时通道） |
| 部署 | Docker Compose 单机部署 |

### 1.3 设计原则

- **每个 Graph 节点独立配置模型**：不同节点可使用不同 Provider 和模型，按需匹配能力与成本
- **多模态优先**：卡牌识别环节使用 Vision 模型，自动识别+生成人设
- **Graph 编排解耦**：使用 Eino Graph Pipeline 编排 AI 流程，节点可独立测试和替换
- **渐进式复杂度**：HTTP 同步返回为主路径，WebSocket 作为可选扩展

---

## 2. 系统架构

### 2.1 整体架构图

```
┌─────────────────────────────────────────────────────────────┐
│                  HTTP / WebSocket Server                      │
│               (net/http + gorilla/websocket)                  │
├────────────────┬─────────────────────┬──────────────────────┤
│  Card Handler  │  Battle Handler     │  WebSocket Hub        │
│  (卡牌觉醒)    │  (发起对战)          │  (实时推送)           │
├────────────────┴─────────────────────┴──────────────────────┤
│                     Service Layer                             │
│  ┌────────────┐  ┌────────────────┐  ┌──────────────────┐  │
│  │ CardSvc    │  │ MatchSvc       │  │ BattleSvc        │  │
│  │ 觉醒/CRUD  │  │ Redis ZSet     │  │ 调用 AI Engine   │  │
│  └────────────┘  └────────────────┘  └──────────────────┘  │
├─────────────────────────────────────────────────────────────┤
│           AI Engine (Eino Graph Pipeline)                     │
│                                                              │
│  [觉醒 Graph]                                                │
│  RecognizeCard(多模态) → SavePersona(逻辑)                    │
│                                                              │
│  [对战 Graph]                                                │
│  LoadSkills → BuildPrompt → GenerateBattle(LLM) → ParseResult│
│                                                              │
│  每个 LLM 节点独立配置 Provider/Model/Temperature             │
├─────────────────────────────────────────────────────────────┤
│  SQLite (用户/卡牌/战绩)         │  Redis (匹配队列/缓存)     │
└─────────────────────────────────────────────────────────────┘
```

### 2.2 项目目录结构

```text
cyber-brawl-monolith/
├── assets/                          # Prompt 和卡牌剧本资源（热更新）
│   ├── core_prompts/
│   │   ├── battle_engine.md         # 全局对战裁判提示词
│   │   └── card_recognize.md        # 卡牌识别+人设生成提示词
│   └── card_skills/
│       ├── 1001_linchong.md         # 豹子头林冲（预设）
│       └── 1002_lujunyi.md          # 玉麒麟卢俊义（预设）
│
├── cmd/
│   └── server/
│       └── main.go                  # 唯一入口
│
├── internal/
│   ├── config/
│   │   └── config.go               # 应用配置（多节点模型配置）
│   │
│   ├── model/
│   │   ├── card.go                  # 卡牌实体
│   │   ├── user.go                  # 用户实体
│   │   └── battle.go               # 战报实体
│   │
│   ├── store/
│   │   ├── sqlite.go               # SQLite CRUD
│   │   └── redis.go                # Redis 匹配队列
│   │
│   ├── service/
│   │   ├── card_service.go         # 卡牌觉醒（调用识别 Graph）
│   │   ├── match_service.go        # 匹配队列管理
│   │   └── battle_service.go       # 对战编排（调用对战 Graph）
│   │
│   ├── engine/
│   │   ├── graph_awaken.go         # 觉醒 Graph（多模态识别+人设生成）
│   │   ├── graph_battle.go         # 对战 Graph（战报生成）
│   │   ├── nodes_awaken.go         # 觉醒 Graph 节点实现
│   │   ├── nodes_battle.go         # 对战 Graph 节点实现
│   │   └── llm_factory.go          # LLM 客户端工厂（按节点配置创建）
│   │
│   └── server/
│       ├── router.go               # 路由注册
│       ├── handler_card.go         # 卡牌 API handler
│       ├── handler_battle.go       # 对战 API handler
│       └── websocket.go            # WebSocket Hub
│
├── web/                             # H5 前端（Vue 3 + Vite）
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   └── src/
│       ├── main.ts                  # 入口
│       ├── App.vue                  # 根组件
│       ├── router/
│       │   └── index.ts             # 路由配置
│       ├── views/
│       │   ├── Home.vue             # 首页（卡牌列表）
│       │   ├── Awaken.vue           # 卡牌觉醒（拍照上传）
│       │   ├── Battle.vue           # 对战页面（战斗动画）
│       │   └── History.vue          # 战绩历史
│       ├── components/
│       │   ├── CardItem.vue         # 卡牌卡片组件
│       │   ├── BattleRound.vue      # 单回合战斗展示
│       │   └── HpBar.vue            # 血条组件
│       ├── api/
│       │   └── index.ts             # API 请求封装
│       ├── composables/
│       │   └── useWebSocket.ts      # WebSocket 封装
│       └── assets/
│           └── styles/
│               └── main.scss        # 全局样式
│
├── config.yaml                      # 运行时配置
├── go.mod
├── go.sum
└── docker-compose.yml
```

---

## 3. AI Engine 详细设计

### 3.1 核心设计：每节点独立模型配置

系统中所有需要调用 LLM 的节点都可以独立配置 Provider、Model、Temperature 等参数。这允许：

- 多模态识别用高能力模型（Qwen-VL、GPT-4o）
- 战报生成用高性价比模型（DeepSeek）
- 格式修复用低成本轻量模型

**节点模型配置结构：**

```go
type NodeModelConfig struct {
    Provider    string  // deepseek / qwen / zhipu / openai
    Model       string  // 具体模型名
    BaseURL     string  // API endpoint
    APIKey      string  // 密钥
    MaxTokens   int     // 最大输出 token
    Temperature float64 // 创意度
}
```

**LLM 工厂：**

```go
// 根据配置为指定节点创建独立的 ChatModel 实例
func NewChatModelForNode(ctx context.Context, cfg *NodeModelConfig) (model.ChatModel, error) {
    return openai.NewChatModel(ctx, &openai.ChatModelConfig{
        Model:       cfg.Model,
        APIKey:      cfg.APIKey,
        BaseURL:     cfg.BaseURL,
        MaxTokens:   cfg.MaxTokens,
        Temperature: cfg.Temperature,
    })
}
```

### 3.2 觉醒 Graph（卡牌识别 + 人设生成）

```
[START] → [RecognizeCard] → [MergePersona] → [END]
```

| 节点 | 类型 | 模型 | 职责 |
|------|------|------|------|
| RecognizeCard | ChatModel Node | 多模态模型（如 Qwen-VL） | 接收图片，识别卡牌身份，生成人设/招式/垃圾话风格 |
| MergePersona | Lambda Node | 无 | 如果系统有预设 Skill 文件则合并，否则用生成结果 |

**RecognizeCard 节点输入：**
- 用户上传的图片（Base64）
- System Prompt: `assets/core_prompts/card_recognize.md`

**RecognizeCard 期望输出（JSON）：**
```json
{
  "card_name": "豹子头林冲",
  "card_identity": "水浒传角色，东京八十万禁军教头",
  "persona": "生性隐忍、武艺高强，被逼入绝境则爆发惊人杀伤力",
  "skills": [
    {"name": "林家枪法", "description": "虚晃一枪，直取要害"},
    {"name": "风雪山神庙之怒", "description": "寒芒先到，枪出如龙"},
    {"name": "丈八蛇矛横扫", "description": "大范围物理重击"}
  ],
  "trash_talk_style": "冷静、杀人诛心的职场黑话反向嘲讽",
  "sample_trash_talks": [
    "你这个KPI我看是完不成了",
    "请阁下注意你对我说话的底层逻辑"
  ]
}
```

**MergePersona 逻辑：**
1. 检查 `assets/card_skills/` 目录是否有对应的预设文件
2. 有预设 → 以预设为主，AI 生成结果作为补充
3. 无预设 → 完全采用 AI 生成的人设，并持久化存储

### 3.3 对战 Graph（战报生成）

```
[START] → [LoadSkills] → [BuildPrompt] → [GenerateBattle] → [ParseResult] → [END]
```

| 节点 | 类型 | 模型 | 职责 |
|------|------|------|------|
| LoadSkills | Lambda Node | 无 | 从 DB/文件加载双方卡牌的人设数据 |
| BuildPrompt | Lambda Node | 无 | 拼装 battle_engine.md + 双方人设为完整消息 |
| GenerateBattle | ChatModel Node | 文本模型（如 DeepSeek） | 生成 3 回合对战的 JSON 战报 |
| ParseResult | Lambda Node（可选轻量模型） | 可配置 | 解析 JSON、校验格式、计算胜负 |

**Prompt 拼装策略：**

```
System Message: battle_engine.md 内容
User Message:
---
卡牌A人设：
{card_a_persona + skills + trash_talk_style}

卡牌B人设：
{card_b_persona + skills + trash_talk_style}

请开始对决。
---
```

**ParseResult 容错机制：**
1. 尝试直接 JSON 反序列化
2. 失败 → 用正则提取 JSON 数组部分再尝试
3. 仍失败 → 调用 ParseResult 节点的轻量模型修复格式
4. 三次均失败 → 返回错误

### 3.4 卡牌识别提示词模板 (`assets/core_prompts/card_recognize.md`)

```text
你是一个卡牌/手办/盲盒识别专家和角色设定师。

用户会上传一张实体卡牌、手办或盲盒的照片。请完成以下任务：

1. 识别照片中的角色/IP 身份
2. 基于识别结果，生成一份完整的"赛博乱斗"战斗人设

【输出要求】严格按以下 JSON 格式输出，不要包含任何多余解释：
{
  "card_name": "角色名称",
  "card_identity": "角色出处和身份简介（一句话）",
  "persona": "性格特征描述（50字内）",
  "skills": [
    {"name": "招式名称", "description": "招式描述（20字内）"},
    {"name": "招式名称", "description": "招式描述（20字内）"},
    {"name": "招式名称", "description": "招式描述（20字内）"}
  ],
  "trash_talk_style": "垃圾话风格描述（20字内）",
  "sample_trash_talks": ["示例垃圾话1", "示例垃圾话2"]
}
```

---

## 4. 数据模型

### 4.1 User（用户）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT PK | 用户唯一ID |
| nickname | TEXT | 昵称 |
| avatar_url | TEXT | 头像URL |
| created_at | DATETIME | 注册时间 |

### 4.2 Card（卡牌模板）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT PK | 卡牌ID（如 "1001"） |
| name | TEXT | 卡牌名称 |
| skill_file | TEXT | 对应 Skill 文件路径（可为空） |
| base_hp | INT | 基础血量（默认100） |
| is_preset | BOOLEAN | 是否为系统预设卡牌 |

### 4.3 UserCard（用户卡牌实例）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT PK | 实例ID |
| user_id | TEXT FK | 用户ID |
| card_id | TEXT FK | 卡牌ID |
| persona | TEXT | AI 生成/合并后的人设描述 |
| skills_json | TEXT | 招式列表 JSON |
| trash_talk_style | TEXT | 垃圾话风格 |
| image_url | TEXT | 用户上传的原始图片URL |
| score | INT | 天梯积分（默认1000） |
| awakened_at | DATETIME | 觉醒时间 |

### 4.4 BattleRecord（战报）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT PK | 战报ID |
| attacker_user_id | TEXT | 发起方用户ID |
| attacker_card_id | TEXT | 发起方 UserCard ID |
| defender_user_id | TEXT | 对手用户ID |
| defender_card_id | TEXT | 对手 UserCard ID |
| reports_json | TEXT | 完整战报 JSON |
| winner_card_id | TEXT | 获胜方 UserCard ID |
| score_change | INT | 积分变动值 |
| created_at | DATETIME | 对战时间 |

---

## 5. API 接口设计

### 5.1 卡牌觉醒

**`POST /api/v1/card/awaken`**

Content-Type: `multipart/form-data`

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| user_id | string | 是 | 用户ID |
| image | file | 是 | 卡牌照片 |
| card_id | string | 否 | 可选指定卡牌ID（跳过识别） |

**响应：**
```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "user_card_id": "uc_001",
    "card_id": "1001",
    "card_name": "豹子头林冲",
    "recognized_from_image": true,
    "persona": "原东京八十万禁军教头，生性隐忍...",
    "skills": [
      {"name": "林家枪法", "description": "虚晃一枪，直取要害"},
      {"name": "风雪山神庙之怒", "description": "寒芒先到，枪出如龙"},
      {"name": "丈八蛇矛横扫", "description": "大范围物理重击"}
    ],
    "trash_talk_style": "职场黑话式冷嘲讽",
    "score": 1000
  }
}
```

### 5.2 获取用户卡牌列表

**`GET /api/v1/card/list?user_id=user_8888`**

**响应：**
```json
{
  "code": 0,
  "data": {
    "cards": [
      {
        "user_card_id": "uc_001",
        "card_name": "豹子头林冲",
        "score": 1050,
        "image_url": "/uploads/xxx.jpg",
        "awakened_at": "2026-06-05T10:00:00Z"
      }
    ]
  }
}
```

### 5.3 发起对战

**`POST /api/v1/battle/match`**

```json
{
  "user_id": "user_8888",
  "user_card_id": "uc_001"
}
```

**响应：**
```json
{
  "code": 0,
  "data": {
    "battle_id": "b_7777777",
    "my_card": {"id": "uc_001", "name": "豹子头林冲", "hp": 100},
    "opponent_card": {"id": "uc_002", "name": "玉麒麟卢俊义", "hp": 100},
    "reports": [
      {
        "round": 1,
        "attacker": "豹子头林冲",
        "action": "林家枪法",
        "trash_talk": "阁下这招破绽百出，看来你全盘的底层逻辑都有问题。",
        "damage": 25
      },
      {
        "round": 2,
        "attacker": "玉麒麟卢俊义",
        "action": "麒麟黄金矛",
        "trash_talk": "教头莫要口舌之快，且看我这枪能不能打穿你的KPI！",
        "damage": 30
      },
      {
        "round": 3,
        "attacker": "豹子头林冲",
        "action": "风雪山神庙之怒",
        "trash_talk": "到此为止了，今天就让你的职业生涯在风雪里毕业吧！",
        "damage": 45
      }
    ],
    "winner": "uc_001",
    "score_change": 15
  }
}
```

### 5.4 对战历史

**`GET /api/v1/battle/history?user_id=user_8888&page=1&size=20`**

### 5.5 WebSocket

**`WS /ws?user_id=user_8888`**

事件类型：
- `battle_start`: 对战开始通知
- `round_result`: 单回合结果推送
- `battle_end`: 对战结束通知

---

## 6. 匹配机制

### 6.1 Redis Sorted Set 匹配

- **Key**: `match:queue`
- **Score**: UserCard 的天梯积分
- **Member**: `{user_id}:{user_card_id}`

### 6.2 匹配流程

1. 用户发起匹配 → 从 ZSet 中 `ZRANGEBYSCORE` 找积分 ±100 范围内的卡牌
2. 排除自己的卡牌，随机选一个对手
3. 无合适对手 → 扩大到 ±200
4. 仍无 → 全库随机抽取
5. 匹配成功后从队列移除双方

### 6.3 积分变动规则（MVP 简化版）

- 胜者 +15 分
- 败者 -10 分
- 积分最低不低于 0

---

## 7. 配置管理

```yaml
server:
  port: 8080
  mode: debug
  upload_dir: ./uploads

engine:
  prompts_dir: ./assets/core_prompts
  skills_dir: ./assets/card_skills
  retry_count: 2

  nodes:
    recognize_card:
      provider: qwen
      model: qwen-vl-plus
      base_url: https://dashscope.aliyuncs.com/compatible-mode/v1
      api_key: ${QWEN_VL_API_KEY}
      max_tokens: 512
      temperature: 0.3

    generate_battle:
      provider: deepseek
      model: deepseek-chat
      base_url: https://api.deepseek.com/v1
      api_key: ${DEEPSEEK_API_KEY}
      max_tokens: 1024
      temperature: 0.8

    parse_result:
      provider: deepseek
      model: deepseek-chat
      base_url: https://api.deepseek.com/v1
      api_key: ${DEEPSEEK_API_KEY}
      max_tokens: 256
      temperature: 0.1

storage:
  sqlite_path: ./data/cyber_brawl.db
  redis_addr: localhost:6379
  redis_password: ""
  redis_db: 0

battle:
  total_rounds: 3
  base_hp: 100
  match_score_range: 100
  win_score: 15
  lose_score: 10
```

---

## 8. 错误处理

| 场景 | 策略 |
|------|------|
| LLM 调用超时/失败 | 重试 2 次，间隔 1s/2s |
| LLM 输出 JSON 格式异常 | 正则提取 → 轻量模型修复 → 重试 |
| 多模态识别失败 | 降级为手动选择（返回提示让前端展示卡牌列表） |
| Redis 不可用 | 降级为内存随机匹配 |
| 统一错误响应格式 | `{"code": -1, "msg": "具体错误", "data": null}` |

---

## 9. 技术依赖

| 包 | 用途 |
|------|------|
| github.com/cloudwego/eino | AI Graph Pipeline 框架 |
| github.com/cloudwego/eino-ext | Eino 扩展（OpenAI ChatModel 实现） |
| github.com/gorilla/websocket | WebSocket |
| github.com/mattn/go-sqlite3 | SQLite 驱动 |
| github.com/redis/go-redis/v9 | Redis 客户端 |
| gopkg.in/yaml.v3 | 配置解析 |
| github.com/google/uuid | UUID 生成 |

---

## 10. H5 前端设计

### 10.1 技术栈

| 技术 | 版本 | 用途 |
|------|------|------|
| Vue 3 | 3.4+ | 响应式 UI 框架 |
| Vite | 5+ | 构建工具 |
| TypeScript | 5+ | 类型安全 |
| Vue Router | 4+ | 页面路由 |
| Vant 4 | 4+ | 移动端 UI 组件库 |
| Axios | 1+ | HTTP 请求 |

### 10.2 页面结构

| 页面 | 路由 | 功能 |
|------|------|------|
| 首页 | `/` | 展示用户已觉醒的卡牌列表，入口按钮 |
| 卡牌觉醒 | `/awaken` | 拍照/上传图片 → 展示 AI 识别结果 → 确认觉醒 |
| 对战 | `/battle` | 选择卡牌 → 匹配 → 逐回合播放战斗动画 |
| 战绩 | `/history` | 历史对战记录列表 |

### 10.3 核心交互设计

**卡牌觉醒流程：**
1. 用户点击"拍照觉醒"按钮
2. 调起摄像头/相册，选择图片
3. 上传图片，显示加载动画（"AI 正在唤醒你的卡牌..."）
4. 展示识别结果：卡牌名称、人设、招式、垃圾话风格
5. 用户确认 → 觉醒成功，回到首页

**对战播放流程（视觉欺骗）：**
1. 用户选择卡牌，点击"赛博乱斗"
2. 显示匹配动画（实际是 HTTP 等待 AI 生成）
3. 收到完整战报 JSON 后，前端逐回合定时播放：
   - 每 2.5 秒展示一回合
   - 攻击方卡牌高亮 + 招式动效
   - 弹出垃圾话气泡
   - 对方血条扣减动画
4. 3 回合结束，展示胜负结果 + 积分变动

### 10.4 前后端集成

- 开发环境：Vite 代理 `/api` 和 `/ws` 到后端 Go 服务（`vite.config.ts` 中配置 proxy）
- 生产环境：Go 后端同时托管前端静态文件（`web/dist/`），或通过 Nginx 分发
- WebSocket：前端通过 `useWebSocket` composable 建立连接，支持断线重连

### 10.5 移动端适配

- 使用 Vant 4 移动端组件（按钮、列表、弹窗、上传等）
- viewport 适配：`<meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0">`
- 设计稿按 375px 宽度，使用 `postcss-px-to-viewport` 或 rem 方案适配

---

## 11. MVP 范围边界

### 包含

- H5 前端页面（Vue 3 四个核心页面）
- 卡牌觉醒（拍照 → 多模态识别 → 生成人设）
- 天梯匹配（Redis ZSet 积分匹配）
- AI 对战（3 回合战报生成 + 前端逐回合动画播放）
- 战绩记录与积分系统
- HTTP API + WebSocket 推送
- 多 LLM Provider 支持，每节点独立配置

### 不包含

- 用户认证/鉴权（MVP 阶段用简单 user_id 标识）
- 支付/虚拟道具购买
- 社交功能（好友、分享、截图发圈）
- 微信小程序原生版本
- 卡牌图片 OCR 精细识别
- 多人同步对战
