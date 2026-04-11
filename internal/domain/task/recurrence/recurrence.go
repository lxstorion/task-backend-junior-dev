package recurrence

import "time"

type RecurrenceType string
type RecurrenceRule interface {
	NextDate(time.Time) (time.Time, error)
}

const (
	RecurrenceDaily    RecurrenceType = "daily"
	RecurrenceMonthly  RecurrenceType = "monthly"
	RecurrenceConcrete RecurrenceType = "concrete"
	RecurrenceEven     RecurrenceType = "even"
	RecurrenceOdd      RecurrenceType = "odd"
)

type Recurrence struct {
	Type RecurrenceType
	Rule RecurrenceRule
}

func (rt RecurrenceType) Valid() bool {
	switch rt {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceConcrete, RecurrenceEven, RecurrenceOdd:
		return true

	default:
		return false
	}
}
