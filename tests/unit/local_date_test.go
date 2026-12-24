package unit_test

import (
	"encoding/json"
	"testing"
	"time"

	"api/internal/presentation/http/httpx"

	"github.com/stretchr/testify/require"
)

func TestLocalDate_JSON(t *testing.T) {
	var date httpx.LocalDate
	require.NoError(t, json.Unmarshal([]byte(`"2026-05-14"`), &date))
	require.Equal(t, time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC), date.Time())
	encoded, err := json.Marshal(date)
	require.NoError(t, err)
	require.JSONEq(t, `"2026-05-14"`, string(encoded))
	for _, value := range []string{`null`, `""`} {
		require.NoError(t, json.Unmarshal([]byte(value), &date))
		require.True(t, date.Time().IsZero())
	}
	for _, value := range []string{`"14.05.2026"`, `"2026-05-14T14:00:00"`, `"2026-02-30"`, `"2026-05-4"`, `14`} {
		err := json.Unmarshal([]byte(value), &date)
		require.ErrorContains(t, err, "invalid date value:")
		require.ErrorContains(t, err, "(expected YYYY-MM-DD)")
	}
}

func TestNewLocalDate_PreservesCalendarDay(t *testing.T) {
	local := time.Date(2026, time.May, 14, 0, 15, 0, 0, time.FixedZone("UTC+3", 3*60*60))
	got := httpx.NewLocalDate(local)
	require.Equal(t, time.Date(2026, time.May, 14, 0, 0, 0, 0, time.UTC), got.Time())
}
