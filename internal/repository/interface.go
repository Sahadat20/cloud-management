package repository

import (
	"context"

	"github.com/Sahadat20/cloud-management/internal/models"
	"github.com/google/uuid"
)

type InstanceRepository interface {
	Create(ctx context.Context, instance *models.Instance) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Instance, error)
	ListAll(ctx context.Context) ([]*models.Instance, error)
	Update(ctx context.Context, instance *models.Instance) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.InstanceStatus) error
}
