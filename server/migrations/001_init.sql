-- 室内设计工作室平台 - 初始化数据库

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 用户表
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    phone VARCHAR(20) NOT NULL UNIQUE,
    nickname VARCHAR(50) DEFAULT '',
    avatar TEXT DEFAULT '',
    role VARCHAR(20) NOT NULL DEFAULT 'customer',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 户型图表
CREATE TABLE floor_plans (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    image_url TEXT NOT NULL,
    original_filename VARCHAR(255) NOT NULL DEFAULT '',
    parse_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    parsed_data JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 对话会话表
CREATE TABLE conversations (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    floor_plan_id BIGINT NOT NULL REFERENCES floor_plans(id),
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    ai_analysis JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 对话消息表
CREATE TABLE messages (
    id BIGSERIAL PRIMARY KEY,
    conversation_id BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    images JSONB DEFAULT '[]',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 设计方案表
CREATE TABLE designs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    conversation_id BIGINT NOT NULL REFERENCES conversations(id),
    floor_plan_id BIGINT NOT NULL REFERENCES floor_plans(id),
    type VARCHAR(20) NOT NULL,
    room_name VARCHAR(100),
    image_url TEXT NOT NULL DEFAULT '',
    has_watermark BOOLEAN DEFAULT TRUE,
    status VARCHAR(20) NOT NULL DEFAULT 'generating',
    redo_count INT DEFAULT 0,
    feedback TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 参考案例表
CREATE TABLE design_references (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    conversation_id BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    description TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 设计师表（后续扩展）
CREATE TABLE designers (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    name VARCHAR(50) NOT NULL,
    bio TEXT DEFAULT '',
    portfolio JSONB DEFAULT '[]',
    phone VARCHAR(20) DEFAULT '',
    wechat VARCHAR(50) DEFAULT '',
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 索引
CREATE INDEX idx_floor_plans_user_id ON floor_plans(user_id);
CREATE INDEX idx_conversations_user_id ON conversations(user_id);
CREATE INDEX idx_messages_conversation_id ON messages(conversation_id);
CREATE INDEX idx_designs_user_id ON designs(user_id);
CREATE INDEX idx_designs_floor_plan_id ON designs(floor_plan_id);
CREATE INDEX idx_references_conversation_id ON design_references(conversation_id);
