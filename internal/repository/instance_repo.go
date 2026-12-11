package repository

import (
	"context"
	"errors"

	"github.com/Sahadat20/cloud-management/internal/models"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInstanceNotFound = errors.New("instance not found")

type instanceRepository struct {
	pool *pgxpool.Pool
}

func NewInstanceRepository(pool *pgxpool.Pool) *instanceRepository {
	return &instanceRepository{
		pool: pool,
	}
}

func (r *instanceRepository) Create(ctx context.Context, instance *models.Instance) error {
	query := `
		INSERT INTO instances (id, aws_instance_id, instance_type, name, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING created_at, updated_at`
	if instance.ID == uuid.Nil {
		instance.ID = uuid.New()
	}
	if instance.Status == "" {
		instance.Status = models.StatusPending
	}
	return r.pool.QueryRow(ctx, query,
		instance.ID,
		instance.AWSInstanceID,
		instance.InstanceType,
		instance.Name,
		instance.Status,
	).Scan(&instance.CreatedAt, &instance.UpdatedAt)
}
