package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/studio/design-server/internal/model"
)

type DesignRepo struct {
	db *sqlx.DB
}

func NewDesignRepo(db *sqlx.DB) *DesignRepo {
	return &DesignRepo{db: db}
}

func (r *DesignRepo) Create(ctx context.Context, d *model.Design) error {
	return r.db.QueryRowxContext(ctx,
		`INSERT INTO designs (user_id, conversation_id, floor_plan_id, type, room_name, image_url, has_watermark, status, feedback, prompt, negative_prompt, seed, parent_id, feedback_struct)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING id, created_at`,
		d.UserID, d.ConversationID, d.FloorPlanID, d.Type, d.RoomName, d.ImageURL, d.HasWatermark, d.Status,
		d.Feedback, d.Prompt, d.NegativePrompt, d.Seed, d.ParentID, d.FeedbackStruct,
	).Scan(&d.ID, &d.CreatedAt)
}

func (r *DesignRepo) GetByID(ctx context.Context, id int64) (*model.Design, error) {
	var d model.Design
	err := r.db.GetContext(ctx, &d, "SELECT * FROM designs WHERE id = $1", id)
	return &d, err
}

func (r *DesignRepo) ListByFloorPlan(ctx context.Context, floorPlanID int64) ([]model.Design, error) {
	var designs []model.Design
	err := r.db.SelectContext(ctx, &designs,
		"SELECT * FROM designs WHERE floor_plan_id = $1 ORDER BY created_at DESC", floorPlanID)
	return designs, err
}

func (r *DesignRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE designs SET status = $1 WHERE id = $2", status, id)
	return err
}

func (r *DesignRepo) IncrementRedoCount(ctx context.Context, id int64, feedback string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE designs SET redo_count = redo_count + 1, feedback = $1 WHERE id = $2",
		feedback, id)
	return err
}
