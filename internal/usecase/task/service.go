package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	recurrence "example.com/taskservice/internal/domain/task/recurrence"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	var recurrence *recurrence.Recurrence
	if input.Recurrence != nil {
		recurrence, err = mapInputToRecurrence(*normalized.Recurrence)
		if err != nil {
			return nil, err
		}
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  recurrence,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	var recurrence *recurrence.Recurrence
	if input.Recurrence != nil {
		recurrence, err = mapInputToRecurrence(*normalized.Recurrence)
		if err != nil {
			return nil, err
		}
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		UpdatedAt:   s.now(),
		Recurrence:  recurrence,
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		if !input.Recurrence.Type.Valid() {
			return CreateInput{}, fmt.Errorf("%w: invalid recurrence type")
		}
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		if !input.Recurrence.Type.Valid() {
			return UpdateInput{}, fmt.Errorf("%w: invalid recurrence type")
		}
	}

	return input, nil
}

func mapInputToRecurrence(input RecurrenceInput) (*recurrence.Recurrence, error) {
	var rule recurrence.RecurrenceRule

	switch input.Type {
	case recurrence.RecurrenceDaily:
		type DailyConfig struct {
			Interval int
		}
		var cfg DailyConfig
		err := json.Unmarshal(input.Config, &cfg)
		if err != nil {
			return nil, err
		}
		rule = &recurrence.DailyRule{
			Interval: cfg.Interval,
		}

	case recurrence.RecurrenceMonthly:
		type MonthlyConfig struct {
			Day int
		}
		var cfg MonthlyConfig
		err := json.Unmarshal(input.Config, &cfg)
		if err != nil {
			return nil, err
		}
		rule = &recurrence.MonthlyRule{
			Day: cfg.Day,
		}

	case recurrence.RecurrenceConcrete:
		type ConcreteDatesConfig struct {
			Dates []time.Time
		}
		var cfg ConcreteDatesConfig
		err := json.Unmarshal(input.Config, &cfg)
		if err != nil {
			return nil, err
		}
		rule = &recurrence.ConcreteDatesRule{
			Dates: cfg.Dates,
		}

	case recurrence.RecurrenceEven:
		type EvenDayConfig struct {
			Even bool
		}
		var cfg EvenDayConfig
		err := json.Unmarshal(input.Config, &cfg)
		if err != nil {
			return nil, err
		}
		rule = &recurrence.EvenOddDaysRule{
			Even: cfg.Even,
		}

	default:
		return nil, errors.New("cannot parse to recurrence config")
	}

	return &recurrence.Recurrence{
		Type: input.Type,
		Rule: rule,
	}, nil
}
