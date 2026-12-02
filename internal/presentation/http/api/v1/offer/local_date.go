package offerhttp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

const localDateLayout = "2006-01-02"

// LocalDate — календарная дата без времени и часового пояса.
type LocalDate struct {
	date time.Time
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
