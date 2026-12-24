package httpx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

const localDateLayout = time.DateOnly

// LocalDate — календарная дата без времени и часового пояса.
type LocalDate struct {
	date time.Time
}

// NewLocalDate берёт календарную дату в часовом поясе исходного значения и возвращает её в UTC.
func NewLocalDate(value time.Time) LocalDate {
	return LocalDate{date: time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)}
}

// Time возвращает полночь указанной даты в UTC.
func (d LocalDate) Time() time.Time {
	return d.date
}

// UnmarshalJSON читает дату YYYY-MM-DD. У null и пустой строки дата отсутствует.
func (d *LocalDate) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return invalidLocalDate(data)
	}
	if raw == "" {
		d.date = time.Time{}
		return nil
	}
	date, err := time.Parse(localDateLayout, raw)
	if err != nil || date.Format(localDateLayout) != raw {
		return invalidLocalDate(data)
	}
	d.date = date
	return nil
}

// MarshalJSON записывает дату в формате YYYY-MM-DD.
func (d LocalDate) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.date.Format(localDateLayout))
}

func invalidLocalDate(data []byte) error {
	return fmt.Errorf("invalid date value: %s (expected YYYY-MM-DD)", bytes.TrimSpace(data))
}
