package handlers

import (
	"encoding/json"
	"errors"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	recurrence "example.com/taskservice/internal/domain/task/recurrence"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  recurrenceDTO     `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Recurrence  recurrenceDTO     `json:"recurrence,omitempty"`
}

type recurrenceDTO struct {
	Type   recurrence.RecurrenceType `json:"recurrence_type"`
	Config json.RawMessage           `json:"config"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {

	recurrenceDto, _ := newRecurrenceDTO(task.Recurrence)

	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
		Recurrence:  recurrenceDto,
	}
}

func newRecurrenceDTO(rec *recurrence.Recurrence) (recurrenceDTO, error) {

	var cfg any

	switch v := rec.Rule.(type) {
	case *recurrence.DailyRule:
		cfg = struct {
			Interval int `json:"interval"`
		}{
			Interval: v.Interval,
		}

	case *recurrence.MonthlyRule:
		cfg = struct {
			Day int
		}{
			Day: v.Day,
		}

	case *recurrence.ConcreteDatesRule:
		cfg = struct {
			Dates []time.Time
		}{
			Dates: v.Dates,
		}

	case *recurrence.EvenOddDaysRule:
		cfg = struct {
			Even bool
		}{
			Even: v.Even,
		}

	default:
		return recurrenceDTO{}, errors.New("cannot parse")
	}

	config, err := json.Marshal(cfg)
	if err != nil {
		return recurrenceDTO{}, err
	}

	return recurrenceDTO{
		Type:   rec.Type,
		Config: config,
	}, nil
}
