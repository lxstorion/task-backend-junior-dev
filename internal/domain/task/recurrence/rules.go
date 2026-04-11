package recurrence

import (
	"errors"
	"sort"
	"time"
)

type DailyRule struct {
	Interval int
}

type MonthlyRule struct {
	Day int
}

type ConcreteDatesRule struct {
	Dates []time.Time
}

type EvenOddDaysRule struct {
	Even bool
}

func (r *DailyRule) Valid() bool {
	if r.Interval <= 0 || r.Interval > 365 {
		return false
	}

	return true
}

func (r *DailyRule) NextDate(from time.Time) (time.Time, error) {
	return from.AddDate(0, 0, r.Interval), nil
}

func (r *MonthlyRule) Valid() bool {
	if r.Day <= 0 || r.Day > 30 {
		return false
	}

	return true
}

func (r *MonthlyRule) NextDate(from time.Time) (time.Time, error) {
	for i := 1; i < 31; i++ {
		candidate := from.AddDate(0, 0, i)

		if candidate.Day() == r.Day {
			return candidate, nil
		}
	}

	return time.Time{}, errors.New("no future date found")
}

func (r *ConcreteDatesRule) Valid() bool {
	if len(r.Dates) == 0 {
		return false
	}

	return true
}

func (r *ConcreteDatesRule) NextDate(from time.Time) (time.Time, error) {

	sort.Slice(r.Dates, func(i, j int) bool {
		return r.Dates[i].Before(r.Dates[j])
	})

	for _, date := range r.Dates {
		if from.After(date) {
			continue
		}
		return date, nil
	}

	return time.Time{}, errors.New("no future date found")
}

func (r *EvenOddDaysRule) NextDate(from time.Time) (time.Time, error) {
	for i := 1; i <= 31; i++ {
		candidate := from.AddDate(0, 0, i)

		if r.Even && candidate.Day()%2 == 0 {
			return candidate, nil
		}
		if !r.Even && candidate.Day()%2 != 0 {
			return candidate, nil
		}
	}

	return time.Time{}, errors.New("no future date found")
}
