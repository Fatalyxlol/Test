package task

import (
	"fmt"
	"slices"
	"time"
)

var recurrenceLocation = time.FixedZone("UTC+3", 3*60*60)

type RecurrenceType string

const (
	RecurrenceDaily       RecurrenceType = "daily"
	RecurrenceMonthlyDay  RecurrenceType = "monthly_day"
	RecurrenceSpecific    RecurrenceType = "specific_dates"
	RecurrenceEvenOddDays RecurrenceType = "even_odd_days"
)

type DayParity string

const (
	DayParityEven DayParity = "even"
	DayParityOdd  DayParity = "odd"
)

type Recurrence struct {
	Type          RecurrenceType `json:"type"`
	DailyEvery    int            `json:"daily_every,omitempty"`
	MonthlyDay    int            `json:"monthly_day,omitempty"`
	SpecificDates []string       `json:"specific_dates,omitempty"`
	DayParity     DayParity      `json:"day_parity,omitempty"`
}

func (r RecurrenceType) Valid() bool {
	switch r {
	case RecurrenceDaily, RecurrenceMonthlyDay, RecurrenceSpecific, RecurrenceEvenOddDays:
		return true
	default:
		return false
	}
}

func (p DayParity) Valid() bool {
	return p == DayParityEven || p == DayParityOdd
}

func (r Recurrence) Validate() error {
	if !r.Type.Valid() {
		return fmt.Errorf("invalid recurrence type")
	}

	switch r.Type {
	case RecurrenceDaily:
		if r.DailyEvery <= 0 {
			return fmt.Errorf("daily_every must be positive")
		}
	case RecurrenceMonthlyDay:
		if r.MonthlyDay < 1 || r.MonthlyDay > 30 {
			return fmt.Errorf("monthly_day must be in range [1..30]")
		}
	case RecurrenceSpecific:
		if len(r.SpecificDates) == 0 {
			return fmt.Errorf("specific_dates must not be empty")
		}
		for _, date := range r.SpecificDates {
			if _, err := time.ParseInLocation("2006-01-02", date, recurrenceLocation); err != nil {
				return fmt.Errorf("specific_dates must contain dates in YYYY-MM-DD format")
			}
		}
	case RecurrenceEvenOddDays:
		if !r.DayParity.Valid() {
			return fmt.Errorf("day_parity must be even or odd")
		}
	}

	return nil
}

func (r Recurrence) GenerateDates(from, to time.Time) ([]string, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}

	fromDate := truncateDate(from)
	toDate := truncateDate(to)
	if toDate.Before(fromDate) {
		return nil, fmt.Errorf("invalid range: to is before from")
	}

	dates := make([]string, 0)
	switch r.Type {
	case RecurrenceDaily:
		for current := fromDate; !current.After(toDate); current = current.AddDate(0, 0, r.DailyEvery) {
			dates = append(dates, current.Format("2006-01-02"))
		}
	case RecurrenceMonthlyDay:
		for year, month := fromDate.Year(), fromDate.Month(); ; {
			current := time.Date(year, month, r.MonthlyDay, 0, 0, 0, 0, recurrenceLocation)
			if current.After(toDate) {
				break
			}
			if !current.Before(fromDate) {
				dates = append(dates, current.Format("2006-01-02"))
			}
			nextMonth := current.AddDate(0, 1, 0)
			year, month = nextMonth.Year(), nextMonth.Month()
		}
	case RecurrenceSpecific:
		for _, rawDate := range r.SpecificDates {
			current, err := time.ParseInLocation("2006-01-02", rawDate, recurrenceLocation)
			if err != nil {
				continue
			}
			current = truncateDate(current)
			if !current.Before(fromDate) && !current.After(toDate) {
				dates = append(dates, current.Format("2006-01-02"))
			}
		}
	case RecurrenceEvenOddDays:
		for current := fromDate; !current.After(toDate); current = current.AddDate(0, 0, 1) {
			day := current.Day()
			if r.DayParity == DayParityEven && day%2 == 0 {
				dates = append(dates, current.Format("2006-01-02"))
			}
			if r.DayParity == DayParityOdd && day%2 != 0 {
				dates = append(dates, current.Format("2006-01-02"))
			}
		}
	}

	slices.Sort(dates)

	return dates, nil
}

func truncateDate(value time.Time) time.Time {
	local := value.In(recurrenceLocation)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, recurrenceLocation)
}

func RecurrenceLocation() *time.Location {
	return recurrenceLocation
}
