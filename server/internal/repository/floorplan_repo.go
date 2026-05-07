package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/studio/design-server/internal/model"
)

type FloorPlanRepo struct {
	db *sqlx.DB
}

func NewFloorPlanRepo(db *sqlx.DB) *FloorPlanRepo {
	return &FloorPlanRepo{db: db}
}

func (r *FloorPlanRepo) Create(ctx context.Context, fp *model.FloorPlan) error {
	return r.db.QueryRowxContext(ctx,
		`INSERT INTO floor_plans (user_id, image_url, original_filename, parse_status)
		 VALUES ($1, $2, $3, 'pending') RETURNING id, created_at`,
		fp.UserID, fp.ImageURL, fp.OriginalFilename).Scan(&fp.ID, &fp.CreatedAt)
}

func (r *FloorPlanRepo) GetByID(ctx context.Context, id int64) (*model.FloorPlan, error) {
	var fp model.FloorPlan
	err := r.db.GetContext(ctx, &fp, "SELECT * FROM floor_plans WHERE id = $1", id)
	return &fp, err
}

func (r *FloorPlanRepo) UpdateParsedData(ctx context.Context, id int64, status string, data interface{}) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE floor_plans SET parse_status = $1, parsed_data = $2 WHERE id = $3",
		status, data, id)
	return err
}

func (r *FloorPlanRepo) UpdateParsedDataWithMeta(ctx context.Context, id int64, status string, data interface{}, rawResponse string, confidence float64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE floor_plans SET parse_status = $1, parsed_data = $2, raw_response = $3, confidence = $4 WHERE id = $5`,
		status, data, rawResponse, confidence, id)
	return err
}

func (r *FloorPlanRepo) UpdateParsedDataByUser(ctx context.Context, id int64, data interface{}) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE floor_plans SET parsed_data = $1, parse_status = 'parsed', confidence = 1.0, parse_version = parse_version + 1 WHERE id = $2`,
		data, id)
	return err
}
