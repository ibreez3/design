# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

AI-powered interior design platform. Users upload floor plans (PNG/JPG/PDF/DXF), AI parses room layout, then through multi-turn chat collects style preferences and generates room-by-room design renderings.

- **Backend**: Go + Gin, PostgreSQL, JWT auth, phone SMS login
- **Frontend**: React 19 + TypeScript + Vite + Tailwind CSS v4 + Zustand
- **AI**: Alibaba Cloud DashScope (Qwen models) for chat/vision/doc; Tongyi Wanx for image generation

## Build & Run

```bash
# Full deploy (build both, stop old, start new)
./deploy.sh

# Backend only (update binary + restart)
./deploy.sh --update

# Dev mode (backend + frontend dev server)
./deploy.sh --dev

# View logs
tail -f server.log

# Backend build only
cd server && go build -o ../design-server ./cmd/server/

# Frontend build only
cd web && npm run build
```

The server binary lives at `./design-server`, PID at `.server.pid`, logs at `server.log`. Backend runs on `:8080`, frontend dev on `:5173`. Production frontend is served by the Go server via `dist/` directory static file serving.

## Architecture

### Backend (`server/`)

```
cmd/server/main.go          — DI wiring, router setup
internal/
  config/config.go           — Viper-based YAML config loading
  handler/handler.go         — HTTP handlers (Gin)
  middleware/auth.go         — JWT auth middleware
  middleware/logger.go        — Zap request logger
  service/
    floorplan.go             — Upload + async AI parsing via goroutine
    conversation.go          — Multi-turn chat with AI context
    design.go                — Image generation via Wanx, formerly watermark
    report.go                — Generate customer need reports
  repository/                — PostgreSQL access via sqlx
pkg/ai/
  provider.go                — ChatProvider/ImageProvider interfaces + shared types
  dashscope.go               — DashScope (Qwen) OpenAI-compatible provider
  deepseek.go                — DeepSeek provider (legacy, can still be used)
  wanx.go                    — Tongyi Wanx image generation provider
  prompts.go                 — System prompts for floor plan analysis, chat, reports
pkg/storage/local.go         — Local filesystem storage for uploads
pkg/sms/sms.go               — SMS verification code (dev: prints to stdout)
pkg/jwt/jwt.go               — JWT token helpers
migrations/001_init.sql      — DB schema
```

**Key design decisions:**
- `ChatProvider` interface has 3 methods: `Chat`, `AnalyzeFloorPlan`, `GenerateReport`
- `ImageProvider` interface has 1 method: `Generate`
- Floor plan parsing is **asynchronous** — upload returns immediately with `parse_status: "pending"`, then a goroutine calls AI. Frontend must poll `GET /floor-plans/:id` to get updated results.
- Config supports switching providers via `ai.chat.provider` value ("dashscope" or "deepseek")

### Frontend (`web/`)

```
src/
  App.tsx                     — Router (React Router v7)
  pages/
    Login/index.tsx           — Phone/SMS login
    Upload/index.tsx          — File upload (drag & drop)
    Analysis/index.tsx        — Polls for AI parsing results, shows room summary
    Workspace/index.tsx       — Main workspace: sidebar + chat + carousel + floor plan
    Preview/index.tsx         — Legacy preview page
    Design/index.tsx          — Room detail grid
    DesignerContact/index.tsx — Contact human designers
  store/
    auth.ts                   — Zustand: token, user, login/logout
    design.ts                 — Zustand: floorPlan, conversation, messages, designs
  services/                   — Axios API wrappers (auth, floorplan, conversation, design)
  components/FilePreview/     — Renders image or iframe (for PDF)
```

**Key flows:**
1. `/login` → SMS code → token stored in localStorage
2. `/upload` → POST floor plan → navigate to `/analysis`
3. `/analysis` → polls `GET /floor-plans/:id` every 1.5s until `parse_status` is "parsed" or "failed"
4. `/workspace` → chat + generate room previews, carousel shows generated images

### API Routes

All under `/api/v1`. Protected routes require `Authorization: Bearer <token>`.

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/auth/send-code` | Send SMS code |
| POST | `/auth/login` | Verify code, return JWT |
| POST | `/floor-plans` | Upload file (multipart) |
| GET | `/floor-plans/:id` | Get parse status + parsed data |
| POST | `/conversations` | Create conversation from floor plan |
| GET | `/conversations/:id` | Get conversation + messages |
| POST | `/conversations/:id/messages` | Send chat message, get AI reply |
| POST | `/designs/generate` | Generate design image (`type`: "preview" or "detailed", optional `room_name`) |
| POST | `/designs/:id/regenerate` | Regenerate with feedback |
| GET | `/designs?floor_plan_id=:id` | List all designs for a floor plan |

### AI Provider Configuration

In `server/configs/config.yaml`:

```yaml
ai:
  chat:
    provider: "dashscope"  # or "deepseek"
    api_key: "sk-xxx"
    model: "qwen3.5-omni-plus-2026-03-15"  # multimodal: chat + vision
    base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
  image:
    provider: "wanx"
    api_key: "sk-xxx"
    model: "wan2.7-image-pro"
    base_url: "https://dashscope.aliyuncs.com/api/v1"
```

The DashScope provider auto-detects file type: images use the configured model with base64-encoded `image_url` content blocks; PDFs use `qwen-long` via the Files API (`file-extract` purpose). Image URLs that are local paths (e.g., `/uploads/xxx.png`) are automatically converted to base64 data URLs before sending to the API.

All AI calls are logged with `[DashScope]`/`[DeepSeek]`/`[Wanx]`/`[FloorPlan]`/`[Conversation]`/`[Design]` prefixes in `server.log`. Request bodies and response bodies are logged (truncated at 2000 chars).

### Database

PostgreSQL at `192.168.0.58:5432`, database `design_studio`. Schema in `server/migrations/001_init.sql`. Key tables: `users`, `floor_plans` (with `parsed_data` JSONB), `conversations` (with `ai_analysis` JSONB), `messages` (with `images` JSONB), `designs`.

### Design Tokens

- Primary: `blue-500` to `sky-500` gradient for branding
- Background: `neutral-50`
- Cards: white + `border-neutral-200` + rounded-2xl + shadow-sm
- User message bubbles: `bg-blue-500 text-white`
- AI message bubbles: `bg-white border-neutral-200 shadow-sm`
