package worker

import (
	"context"
	"errors"
	"fmt"

	"github.com/Sahadat20/cloud-management/internal/models"
	"github.com/Sahadat20/cloud-management/internal/repository"
	"github.com/Sahadat20/cloud-management/internal/service"
	"github.com/google/uuid"
)

type Processor struct {
	instanceRepo repository.InstanceRepository
	ec2Client    service.MockEC2Client
}

func NewProcessor(instanceRepo repository.InstanceRepository, ec2Clint service.MockEC2Client) *Processor {
	return &Processor{
		instanceRepo: instanceRepo,
		ec2Client:    ec2Clint,
	}
}

type ProcessorFunc func(ctx context.Context, job *Job) error

func (p *Processor) Process(ctx context.Context, job *Job) error {
	jobType := job.Type
	switch jobType {
	case JobTypeLaunch:
		return p.ProcessLaunch(ctx, job)
	case JobTypeStart:
		return p.ProcessStart(ctx, job)
	case JobTypeStop:
		return p.ProcessStop(ctx, job)
	case JobTypeTerminate:
		return p.ProcessTerminate(ctx, job)
	default:
		return fmt.Errorf("unknown job type %s", jobType)
	}

}
func (p *Processor) ProcessLaunch(ctx context.Context, job *Job) error {
	payload, err := job.ParseLaunchPayload()
	if err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}
	// validate instance type
	if !models.IsValidInstanceType(payload.InstanceType) {
		return errors.New("Instance type is invalid")
	}
	awsInstanceID, err := p.ec2Client.LaunchInstance(ctx, payload.InstanceType, payload.Name)

	// create instance record on db
	instance := models.Instance{
		AWSInstanceID: awsInstanceID,
		InstanceType:  payload.InstanceType,
		Name:          payload.Name,
		Status:        models.StatusRunning,
	}
	if err := p.instanceRepo.Create(ctx, &instance); err != nil {
		return fmt.Errorf("failed to save instance: %w", err)
	}

	result := LaunchResult{
		InstanceID:    uuid.New(),
		AWSInstanceID: awsInstanceID,
		Status:        string(models.StatusPending),
	}
	return job.SetResult(result)
}
func (p *Processor) ProcessStart(ctx context.Context, job *Job) error {
	payload, err := job.ParseInstancePayload()
	if err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}
	instance, err := p.instanceRepo.GetByID(ctx, payload.InstanceID)
	if err != nil {
		return fmt.Errorf("instance not found: %w", err)
	}

	if instance.Status != models.StatusStopped {
		return errors.New("instance must be stopped to start")
	}

	// Start via EC2
	if err := p.ec2Client.StartInstance(ctx, instance.AWSInstanceID); err != nil {
		return fmt.Errorf("EC2 start failed: %w", err)
	}

	// Update status
	if err := p.instanceRepo.UpdateStatus(ctx, instance.ID, models.StatusRunning); err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}
	return job.SetResult(map[string]string{
		"instance_id": instance.ID.String(),
		"status":      string(models.StatusRunning),
	})
}

func (p *Processor) ProcessStop(ctx context.Context, job *Job) error {
	payload, err := job.ParseInstancePayload()
	if err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	instance, err := p.instanceRepo.GetByID(ctx, payload.InstanceID)
	if err != nil {
		return fmt.Errorf("instance not found: %w", err)
	}
	if instance.Status != models.StatusRunning {
		return errors.New("instance must be running to stop")
	}

	// Stop via EC2
	if err := p.ec2Client.StopInstance(ctx, instance.AWSInstanceID); err != nil {
		return fmt.Errorf("EC2 stop failed: %w", err)
	}

	// Update status
	if err := p.instanceRepo.UpdateStatus(ctx, instance.ID, models.StatusStopped); err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	return job.SetResult(map[string]string{
		"instance_id": instance.ID.String(),
		"status":      string(models.StatusStopped),
	})
}
func (p *Processor) ProcessTerminate(ctx context.Context, job *Job) error {
	payload, err := job.ParseInstancePayload()
	if err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	instance, err := p.instanceRepo.GetByID(ctx, payload.InstanceID)
	if err != nil {
		return fmt.Errorf("instance not found: %w", err)
	}

	if instance.Status == models.StatusTerminated {
		return errors.New("instance already terminated")
	}
	// Terminate via EC2
	if err := p.ec2Client.TerminateInstance(ctx, instance.AWSInstanceID); err != nil {
		return fmt.Errorf("EC2 terminate failed: %w", err)
	}

	// Update status
	if err := p.instanceRepo.UpdateStatus(ctx, instance.ID, models.StatusTerminated); err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	return job.SetResult(map[string]string{
		"instance_id": instance.ID.String(),
		"status":      string(models.StatusTerminated),
	})
}

func CrateLaunchJob(name string, instanceType string) (*Job, error) {
	return NewJob(JobTypeLaunch, LaunchPayload{
		Name:         name,
		InstanceType: instanceType,
	})
}

func CreateStartJob(instanceID uuid.UUID) (*Job, error) {
	return NewJob(JobTypeStart, InstancePayload{
		InstanceID: instanceID,
	})
}
func CreateStopJob(instanceID uuid.UUID) (*Job, error) {
	return NewJob(JobTypeStop, InstancePayload{
		InstanceID: instanceID,
	})
}
func CreateTerminateJob(instanceID uuid.UUID) (*Job, error) {
	return NewJob(JobTypeTerminate, InstancePayload{
		InstanceID: instanceID,
	})
}
