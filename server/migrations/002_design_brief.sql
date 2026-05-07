-- 阶段 A+B 数据库迁移：户型/设计/对话字段扩展

ALTER TABLE floor_plans ADD COLUMN IF NOT EXISTS raw_response TEXT;
ALTER TABLE floor_plans ADD COLUMN IF NOT EXISTS confidence NUMERIC(3,2);
ALTER TABLE floor_plans ADD COLUMN IF NOT EXISTS parse_version INT DEFAULT 1;

ALTER TABLE designs ADD COLUMN IF NOT EXISTS prompt TEXT;
ALTER TABLE designs ADD COLUMN IF NOT EXISTS negative_prompt TEXT;
ALTER TABLE designs ADD COLUMN IF NOT EXISTS seed BIGINT;
ALTER TABLE designs ADD COLUMN IF NOT EXISTS parent_id BIGINT REFERENCES designs(id);
ALTER TABLE designs ADD COLUMN IF NOT EXISTS feedback_struct JSONB;

ALTER TABLE conversations ADD COLUMN IF NOT EXISTS requirement_slots JSONB;
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS design_brief JSONB;
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS brief_status VARCHAR(20) DEFAULT 'collecting';
