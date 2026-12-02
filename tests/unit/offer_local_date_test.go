package unit_test

import (
	"encoding/json"
	"testing"
	"time"

	offerhttp "api/internal/presentation/http/api/v1/offer"

	"github.com/stretchr/testify/require"
)

func TestOfferLocalDate_JSON(t *testing.T) {
	var date offerhttp.LocalDate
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
