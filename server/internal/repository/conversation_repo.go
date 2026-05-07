package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/studio/design-server/internal/model"
)

type ConversationRepo struct {
	db *sqlx.DB
}

func NewConversationRepo(db *sqlx.DB) *ConversationRepo {
	return &ConversationRepo{db: db}
}

func (r *ConversationRepo) Create(ctx context.Context, conv *model.Conversation) error {
	return r.db.QueryRowxContext(ctx,
		`INSERT INTO conversations (user_id, floor_plan_id, status)
		 VALUES ($1, $2, 'active') RETURNING id, created_at, updated_at`,
		conv.UserID, conv.FloorPlanID).Scan(&conv.ID, &conv.CreatedAt, &conv.UpdatedAt)
}

func (r *ConversationRepo) GetByID(ctx context.Context, id int64) (*model.Conversation, error) {
	var conv model.Conversation
	err := r.db.GetContext(ctx, &conv, "SELECT * FROM conversations WHERE id = $1", id)
	return &conv, err
}

func (r *ConversationRepo) UpdateAnalysis(ctx context.Context, id int64, analysis interface{}) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE conversations SET ai_analysis = $1, updated_at = NOW() WHERE id = $2",
		analysis, id)
	return err
}

func (r *ConversationRepo) UpdateSlots(ctx context.Context, id int64, slots interface{}) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE conversations SET requirement_slots = $1, updated_at = NOW() WHERE id = $2",
		slots, id)
	return err
}

func (r *ConversationRepo) UpdateBrief(ctx context.Context, id int64, brief interface{}, status string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE conversations SET design_brief = $1, brief_status = $2, updated_at = NOW() WHERE id = $3",
		brief, status, id)
	return err
}

type MessageRepo struct {
	db *sqlx.DB
}

func NewMessageRepo(db *sqlx.DB) *MessageRepo {
	return &MessageRepo{db: db}
}

func (r *MessageRepo) Create(ctx context.Context, msg *model.Message) error {
	return r.db.QueryRowxContext(ctx,
		`INSERT INTO messages (conversation_id, role, content, images)
		 VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		msg.ConversationID, msg.Role, msg.Content, msg.Images).Scan(&msg.ID, &msg.CreatedAt)
}

func (r *MessageRepo) ListByConversation(ctx context.Context, convID int64) ([]model.Message, error) {
	var msgs []model.Message
	err := r.db.SelectContext(ctx, &msgs,
		"SELECT * FROM messages WHERE conversation_id = $1 ORDER BY created_at ASC", convID)
	return msgs, err
}
