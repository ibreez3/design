---
name: AI Design Flow
overview: 重构户型图解析、多轮对话和效果图生成之间的数据链路，让系统先形成可校验的户型与需求模型，再基于确认后的设计方案生成预览图。保留现有 Go/Gin、React/Zustand、DashScope/Wanx 技术栈，分阶段渐进式改造。
todos:
  - id: schema-migration
    content: 新增/扩展数据库 schema：floor_plans 增加 raw_response/confidence/version、conversations 增加 requirement_slots/design_brief/ready_for_preview、designs 增加 prompt/seed/parent_id/feedback_struct
  - id: floorplan-twopass
    content: 户型分析改成两阶段（vision 先描述 + JSON 抽取重试），增加置信度、缺失项、原始描述，失败时降级
  - id: floorplan-edit-api
    content: 新增户型纠错接口 PATCH /floor-plans/:id 与字段，允许前端修改 rooms/总面积/户型类型并写回 parsed_data
  - id: requirement-slots
    content: 在 ConversationService 引入需求槽位（style/colors/budget/household/lifestyle/special_needs/per_room），每条用户消息后增量更新槽位
  - id: chat-prompt-rewrite
    content: 重写 system prompt：基于槽位状态做结构化追问，仅当核心槽位齐全时才输出 [READY_FOR_PREVIEW]，禁止过早出图
  - id: design-brief
    content: 新增 DesignBrief 结构（整体风格/色调/材质/灯光 + 每个房间的功能/家具/重点），出图前生成并落库，作为 prompt 唯一真实来源
  - id: image-prompt-template
    content: 重写 BuildImagePrompt：分 preview/detailed 模板，加入相机视角、光照、材质、负向词，并对接 Wanx 的 ReferenceURLs 把户型图作为构图约束
  - id: regenerate-feedback
    content: 重写 Regenerate：保留 parent_id 关系，把用户文字反馈结构化到 prompt 增量（保留/调整/替换），不复用旧 chat_summary
  - id: frontend-analysis-edit
    content: Analysis 页支持编辑识别结果（房间增删改、面积、户型），确认后再进入工作台
  - id: frontend-workspace-progress
    content: Workspace 增加“需求收集进度条/槽位卡片”+“方案确认抽屉”，预览图生成前展示 DesignBrief，让用户先确认再出图
  - id: frontend-feedback-ui
    content: 房间效果图卡片增加“喜欢/不喜欢/局部调整”反馈，调用 regenerate 时附带结构化反馈
  - id: observability
    content: 给 [FloorPlan]/[Conversation]/[Design] 日志补充 brief/slots/prompt 快照，方便排查“为什么这张图不像我说的”
isProject: true
---

# AI 空间设计链路改造计划

## 1. 现状诊断

### 1.1 户型图分析问题
- [server/pkg/ai/prompts.go](/Users/sunyang/WorkSpaces/code/design/server/pkg/ai/prompts.go) 里 `promptAnalyzeFloorPlan` 一次性要求模型输出严格 JSON，没有让模型先“描述图像”再抽取，复杂户型经常字段缺失或 JSON 解析失败。
- [server/pkg/ai/dashscope.go](/Users/sunyang/WorkSpaces/code/design/server/pkg/ai/dashscope.go) `AnalyzeFloorPlan` 解析失败直接返回 error，[server/internal/service/floorplan.go](/Users/sunyang/WorkSpaces/code/design/server/internal/service/floorplan.go) 把 `parse_status` 设成 `failed`，没有重试和降级，且没有保留模型原始文字。
- 前端 [web/src/pages/Analysis/index.tsx](/Users/sunyang/WorkSpaces/code/design/web/src/pages/Analysis/index.tsx) 只展示结果，用户无法纠正房间名/面积，错误数据会一路传到出图 prompt。
- DXF/PDF 链路里 PDF 走 `qwen-long`（文字抽取模型），它实际上看不到图，几乎一定输出泛化结果；DXF 当前未做任何专门处理。

### 1.2 多轮对话 + 出图问题
- `BuildChatSystemPrompt` 只把 `parsed_data` 整个字符串塞进 system，没有“当前已知 / 还要问什么”的状态机；模型靠经验追问，常常重复或跳问。
- 触发出图依赖 `[GENERATE_PREVIEW]` 文本标记，由模型自由判断时机；判断错误就过早出图，导致用户感觉“都没问完就乱画”。
- [server/internal/service/design.go](/Users/sunyang/WorkSpaces/code/design/server/internal/service/design.go) `Generate` 把所有 user 消息用分号拼接当 prompt，丢失角色、否定句、修订意图；没有 DesignBrief 这一层，每次出图都是“从原始对话重画”。
- [server/pkg/ai/wanx.go](/Users/sunyang/WorkSpaces/code/design/server/pkg/ai/wanx.go) 已经支持 `ReferenceURLs`，但 `DesignService` 没传入户型图作为参考，预览图与真实户型基本无关。
- `Regenerate` 直接复用 `Generate` 的逻辑，反馈文字仅写进 `feedback` 字段，没有进入下一次 prompt，重画基本等于随机重画。
- 前端在 `handleSend` 里看到 `action === 'generate_preview'` 就立刻发起出图，用户没有“确认 brief”这一步，因此即使 AI 理解对了，用户也无从校正。

## 2. 目标链路

```mermaid
flowchart TD
  Upload[上传户型图] --> Vision[AI 视觉描述]
  Vision --> Extract[结构化抽取 + 置信度]
  Extract --> Confirm[用户确认/纠正]
  Confirm --> Slots[需求槽位状态机]
  Slots -- 槽位齐全 --> Brief[生成 DesignBrief]
  Brief --> BriefConfirm[用户确认 brief]
  BriefConfirm --> Preview[整体预览图 with 户型参考]
  Preview --> RoomGen[逐房间出图 with brief + 反馈]
  RoomGen -- 不满意 --> FeedbackLoop[结构化反馈 -> regenerate]
  RoomGen -- 想要真人 --> Designer[联系设计师]
```

三层数据模型：
- `FloorPlanModel`：rooms、邻接关系、朝向、入户方向、置信度。
- `RequirementSlots`：style、colors、budget、household、lifestyle、special_needs、per_room_overrides。
- `DesignBrief`：整体（风格/色板/材质/灯光/氛围）+ 每个房间（功能/重点家具/动线/禁忌）。

`DesignBrief` 是出图唯一真实来源，对话和户型只为它服务。

## 3. 数据库改造（migrations/002）

新增字段（沿用 JSONB，避免破坏现有数据）：

- `floor_plans`
  - `raw_response TEXT`：保留模型原始描述/JSON 文本，便于排查。
  - `confidence NUMERIC(3,2)`：户型整体置信度。
  - `parse_version INT DEFAULT 1`：用户每次纠错 +1。
- `conversations`
  - `requirement_slots JSONB`：当前已收集的槽位。
  - `design_brief JSONB`：确认后的 brief，未确认时为 null。
  - `brief_status VARCHAR(20)`：`collecting | drafted | confirmed`。
- `designs`
  - `prompt TEXT`：实际下发给图像模型的 prompt（用于复盘）。
  - `negative_prompt TEXT`、`seed BIGINT`、`parent_id BIGINT NULL`。
  - `feedback_struct JSONB`：替代现有 `feedback` 单字段。

迁移文件位置：`server/migrations/002_design_brief.sql`，并更新 [server/internal/model/floorplan.go](/Users/sunyang/WorkSpaces/code/design/server/internal/model/floorplan.go)、[server/internal/model/conversation.go](/Users/sunyang/WorkSpaces/code/design/server/internal/model/conversation.go)、[server/internal/model/design.go](/Users/sunyang/WorkSpaces/code/design/server/internal/model/design.go)。

## 4. 后端改造

### 4.1 户型分析两阶段化

文件：[server/pkg/ai/dashscope.go](/Users/sunyang/WorkSpaces/code/design/server/pkg/ai/dashscope.go)、[server/pkg/ai/prompts.go](/Users/sunyang/WorkSpaces/code/design/server/pkg/ai/prompts.go)、[server/internal/service/floorplan.go](/Users/sunyang/WorkSpaces/code/design/server/internal/service/floorplan.go)。

- 第 1 步 `describeFloorPlan`：让多模态模型用自然语言描述（房间数量、相对位置、推测朝向、入户位置、不确定项）。
- 第 2 步 `extractFloorPlanJSON`：把第 1 步的描述喂给纯文本模型，要求严格 JSON，并要求每个 room 输出 `confidence` 字段。
- 解析失败时最多重试 1 次（用更严格的 “只输出 JSON” system），仍失败则把 `raw_response` 存下并把 `parse_status` 设为 `partial`，让前端走“手动补全”分支而不是 `failed`。
- PDF 分支改成：先用 PDF 渲染第一页为图（或交由 dashscope 的多模态文档模型），不再依赖 `qwen-long` 文字抽取出图像信息。
- DXF 分支单独识别后缀，提示用户“暂不支持 DXF 自动识别，请改传 PNG/JPG/PDF 或手动填写房间”，避免把 DXF 二进制塞给 vision。

新增接口：
- `PATCH /api/v1/floor-plans/:id`：body 是新的 `parsed_data`，鉴权后允许房主修改，写入时 `parse_version += 1`、`parse_status = "parsed"`、`confidence = 1.0`。在 [server/internal/handler/handler.go](/Users/sunyang/WorkSpaces/code/design/server/internal/handler/handler.go) 注册路由，service 层加 `UpdateParsedData(userID, id, data)`。

### 4.2 需求槽位状态机

文件：[server/internal/service/conversation.go](/Users/sunyang/WorkSpaces/code/design/server/internal/service/conversation.go)、[server/pkg/ai/prompts.go](/Users/sunyang/WorkSpaces/code/design/server/pkg/ai/prompts.go) 新增 `pkg/ai/slots.go`。

- 定义 `RequirementSlots` 结构体（与 `NeedAnalysis` 区分：Need 是给设计师看的报告，Slots 是机器状态）。
- 每次 `SendMessage` 在保存用户消息后，先调一次“槽位抽取”small-prompt：传入历史 + 当前 slots，要求模型只返回需要更新的字段（增量 JSON）。merge 后写回 `conversations.requirement_slots`。
- 槽位定义和必填项：
  - 必填：`style`、`color_palette`、`budget_range`、`household.size`、`primary_rooms`。
  - 选填：`pets`、`elderly`、`children`、`lifestyle_tags`、`per_room_overrides`。
- 触发 `[READY_FOR_PREVIEW]` 改成由后端基于槽位完整度判断，不再依赖模型文本标记，避免乱触发。返回给前端的字段从 `action: "generate_preview"` 改为 `action: "ready_for_brief"`。

system prompt 新结构（伪 prompt）：

```
你是室内设计顾问。当前已知信息：
- 户型：{floor_plan_summary}
- 已收集需求：{slots_json}
- 缺失字段：{missing_slots}

请只针对“缺失字段”的第一项追问 1 个问题，不要重复确认已有内容；
回复不超过 120 字，避免连续输出多个问题。
```

### 4.3 DesignBrief 生成

新增 `service.BriefService.Build(convID)`：
- 输入：FloorPlanModel、RequirementSlots、最近 N 条对话（默认 20 条）。
- 输出：`DesignBrief` JSON：
  - `overall`: `{ style, palette, materials, lighting, mood, must_have, must_avoid }`
  - `rooms`: `[{ name, function, key_furniture[], style_notes, lighting, color_focus }]`
- 用一次专门的 chat 调用（temperature=0.2），prompt 强约束 schema；解析失败时降级为基于 slots + 模板的规则版（不阻塞用户）。
- 落库到 `conversations.design_brief`、`brief_status = 'drafted'`。

新接口：
- `POST /api/v1/conversations/:id/brief`：触发生成或返回现有草稿。
- `PUT /api/v1/conversations/:id/brief`：用户编辑后保存，`brief_status = 'confirmed'`。

### 4.4 出图链路重写

文件：[server/internal/service/design.go](/Users/sunyang/WorkSpaces/code/design/server/internal/service/design.go)、[server/pkg/ai/prompts.go](/Users/sunyang/WorkSpaces/code/design/server/pkg/ai/prompts.go)、[server/pkg/ai/wanx.go](/Users/sunyang/WorkSpaces/code/design/server/pkg/ai/wanx.go) 调用方。

`DesignService.Generate` 新流程：
1. 校验 `brief_status == 'confirmed'`，否则返回 409 `brief_not_confirmed`，前端弹出 brief 确认抽屉。
2. 拿到 `DesignBrief`，根据 `designType` 选择模板：
   - `preview`：相机=轴测/俯视，重点描述空间关系，引用户型图作为 `ReferenceURLs`，size 用 `1280*720` 或 `1024*1024`。
   - `detailed`：相机=平视、35mm、自然光，重点描述当前房间的家具/材质/色彩。
3. 拼 prompt 时使用结构化模板，避免“分号拼接”：
   - 风格 + 材质 + 色板 + 主光源 + 关键家具 + 镜头 + 渲染质量（“photoreal interior render, 8k, soft daylight”）。
   - `Negative`：常见 AI 室内通病（畸形家具、双层吊顶错乱、文字水印等）。
4. 把最终 `prompt`、`negative`、`seed`、`reference_urls` 都落到 `designs` 表。
5. 调用 `imageProvider.Generate` 时把户型 `image_url` 加入 `ReferenceURLs`（preview）或同房间已有图作为参考（detailed 重画时）。

`Regenerate`：
- 入参改为 `{ feedback: { liked: [], disliked: [], adjust: [{target, instruction}] } }`，前端用结构化反馈卡片采集；旧 `feedback string` 保留向后兼容（模型抽取成结构化）。
- 在原 prompt 上做“增量补丁”：保留风格/色板，只改用户指定项；写入 `parent_id` 形成迭代树。
- `redo_count` 上限从 1 改为 3，再做更高限额需要登录付费体系（暂不动）。

新增/调整接口：
- `POST /api/v1/designs/generate`：保持 path，但 body 增加 `room_id` 概念，详图按 `floor_plan.parsed_data.rooms[i]` 选择。
- `POST /api/v1/designs/:id/regenerate`：body 改为结构化 feedback。
- `GET /api/v1/designs?conversation_id=...`：新增按对话维度查询，便于工作台显示当前 brief 下的所有图。

### 4.5 可观测性

[server/internal/middleware/logger.go](/Users/sunyang/WorkSpaces/code/design/server/internal/middleware/logger.go) 周边：
- 在 `[FloorPlan]`、`[Conversation]`、`[Design]` 日志中分别打印：vision 描述前 500 字、slots diff、最终 prompt + negative + seed。
- 新增简易 admin 端点 `GET /api/v1/admin/designs/:id/debug`（仅登录用户本人或 admin），返回 prompt/seed/feedback/parent_id 链，方便复盘。

## 5. 前端改造

### 5.1 Analysis 页支持纠错

文件：[web/src/pages/Analysis/index.tsx](/Users/sunyang/WorkSpaces/code/design/web/src/pages/Analysis/index.tsx)、新增 `web/src/services/floorplan.ts` 的 `updateFloorPlan`。

- 解析结果改为可编辑表格：房间名（下拉 + 自定义）、面积（数字输入）、形状、置信度低的房间用黄色提示。
- 增加“添加房间 / 删除房间”按钮，处理 AI 漏识别的情况。
- 增加“户型类型 / 总面积”手动覆盖。
- “开始设计对话”按钮在用户保存后才可点（调用 `PATCH /floor-plans/:id`）。
- `parse_status === 'partial'` 时直接进入编辑态，不再展示“解析失败”。

### 5.2 Workspace 多轮对话进度感知

文件：[web/src/pages/Workspace/index.tsx](/Users/sunyang/WorkSpaces/code/design/web/src/pages/Workspace/index.tsx)、[web/src/store/design.ts](/Users/sunyang/WorkSpaces/code/design/web/src/store/design.ts)、[web/src/services/conversation.ts](/Users/sunyang/WorkSpaces/code/design/web/src/services/conversation.ts)。

- store 新增 `requirementSlots`、`brief`、`briefStatus`，从 `getConversation` 响应同步。
- 顶部加一行“需求进度条”：显示已收集的核心槽位（风格/预算/家庭/重点房间），缺什么高亮什么；点击可跳过或手动填写。
- 把现有“`action === 'generate_preview'` 自动出图”改为：收到 `action: 'ready_for_brief'` 后弹出右侧 “设计方案 brief” 抽屉，展示 brief，用户编辑/确认后再触发 `POST /designs/generate`。
- 抽屉内分两栏：整体（风格/色板/材质）+ 每个房间（可编辑卡片）。

### 5.3 效果图反馈循环

- 右侧轮播图卡片底部新增 “保留 / 调整 / 重画” 三个动作。
- “调整” 弹出小表单：选择目标（沙发/地板/墙色/光线...）+ 指令（更亮/更暖/换成北欧）。
- 提交时调用 `regenerate`，传结构化 feedback；新图带 `parent_id`，UI 上展示成版本链（左右切换看历史）。
- 房间效果图列表按 `room_name` 分组，每个房间可看历史版本，避免现在“同房间多次重画就把列表撑爆”。

### 5.4 兼容旧数据

- 老对话没有 `brief` 时，进入工作台先显示 brief 抽屉空状态 + “生成 brief” 按钮，避免老用户报错。
- 老 `designs` 没有 `prompt/seed`：只读展示，不影响。

## 6. Prompt 工程要点

### 6.1 户型描述（vision）
- system 强调：先列房间数量，再列邻接关系，最后给疑问点；不要直接编造尺寸。
- 用户消息附图，并要求“先描述再编号”。

### 6.2 槽位抽取
- temperature=0.0，max_tokens 小，schema 用 JSON Schema 描述并让模型只输出 diff（避免覆盖已有正确字段）。
- 历史长度截断：最近 12 条 + 已有 slots 摘要。

### 6.3 DesignBrief
- 模板里强制给出“色板 hex、参考案例风格关键词、禁忌清单”，便于后续图像 prompt 可重用。
- temperature=0.2，输出后用 schema 校验，校验失败则回退到规则模板。

### 6.4 图像 prompt 模板（中文 + 英文混合，给 Wanx 友好）
- preview 模板：`整体平面/轴测视角, {style} 风格, 主色 {palette}, 材质 {materials}, 自然光, photoreal interior render, 高清细节, 强调空间关系`，并把户型图作为参考。
- detailed 模板：`{room} 室内效果图, {function} 用途, {key_furniture}, {style} 风格, 主色 {palette}, 材质 {materials}, 35mm 镜头, 柔和自然光, photoreal, 8k`。
- negative：`distorted furniture, extra walls, watermark, text, low-res, cartoon, fisheye distortion`.

## 7. 验收指标

- 户型识别：随机 20 张测试图，房间名准确率 ≥ 85%、解析失败率 ≤ 5%（含降级到 partial）。
- 多轮对话：从首条消息到 `brief_status='confirmed'` 平均轮次 ≤ 6；缺失槽位提示零次重复。
- 出图满意度：第一版预览图“保留”率 ≥ 60%，`redo_count` 平均 ≤ 1.5。
- 一致性：同一 brief 下 detailed 与 preview 的风格关键词一致率 100%（通过比对 prompt 字段）。

## 8. 分阶段实施顺序

1. 阶段 A（1-2 天，最高优先级，立刻提升满意度）
   - 4.4 出图链路重写（含户型图作为参考、prompt 模板、结构化 feedback）。
   - 5.3 效果图反馈循环。
   - 收益：用现有数据立刻让图“更像用户说的”。

2. 阶段 B（2-3 天，解决“户型识别不准”）
   - 4.1 两阶段户型分析 + 接口。
   - 5.1 Analysis 编辑态。
   - 数据库 floor_plans 字段迁移。

3. 阶段 C（3-4 天，解决“多轮对话不收敛”）
   - 4.2 槽位状态机 + 4.3 DesignBrief。
   - 5.2 Workspace 进度条 + brief 抽屉。
   - conversations / designs 字段迁移。

4. 阶段 D（机动）
   - 4.5 可观测性、admin debug 端点。
   - DXF/PDF 分支专项。

每阶段独立可上线，不依赖后续阶段；阶段 A 即使不做 B/C 也能显著降低用户重画频率。

## 9. 风险与回滚

- 槽位抽取多调一次模型 -> 增加成本与延迟。控制：每条消息只多一次 small-prompt（max_tokens 256），并允许通过 config 关闭 `ai.chat.slot_extraction.enabled`。
- DesignBrief 解析失败 -> 阻塞出图。控制：规则模板兜底，且前端允许“跳过 brief 强行出图”（按钮 disabled by default，由 admin flag 开启）。
- 数据库迁移 -> 现有数据无 brief。控制：新字段允许 NULL，老对话进入工作台时延迟生成。
- Wanx ReferenceURLs 不支持本地路径：需要先把户型图通过 `resolveImageURL` 转 base64 或上传到可公网访问的地址。计划阶段 A 内确认（先 base64，若 Wanx v2.7 不支持则改成把户型图先上传到 OSS 或自建公网域名）。
