package unit_test

import (
	"testing"
	"time"

	"api/internal/domain/offer/hotel"

	"github.com/stretchr/testify/require"
)

func validOfferHotel() hotel.Hotel {
	return hotel.Hotel{
		Name: "  Отель  ", Stars: 0, CheckIn: time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC),
		CheckOut: time.Date(2026, 5, 17, 0, 0, 0, 0, time.UTC),
	}
}

func TestOfferHotel_New(t *testing.T) {
	h := validOfferHotel()
	h.Description = "  Номер\nс видом  "
	h.PhotoURLs = []string{"https://example.com/hotel.jpg"}
	got, err := hotel.New(h)
	require.NoError(t, err)
	require.Equal(t, "Отель", got.Name)
	require.Equal(t, h.Description, got.Description)
	require.Equal(t, 0, got.Stars)
	require.Equal(t, []string{}, got.RoomPhotoURLs)
	h.PhotoURLs[0] = "https://example.com/other.jpg"
	require.Equal(t, "https://example.com/hotel.jpg", got.PhotoURLs[0])

	t.Run("выезд не позже заезда", func(t *testing.T) {
		h.CheckOut = h.CheckIn
		_, err := hotel.New(h)
		require.ErrorIs(t, err, hotel.ErrCheckOutNotAfterCheckIn)
	})
	t.Run("управляющий символ", func(t *testing.T) {
		h := validOfferHotel()
		h.ManagerComment = "текст\x00"
		_, err := hotel.New(h)
		require.ErrorAs(t, err, new(*hotel.FieldError))
		require.EqualError(t, err, "ManagerComment: text")
	})
	t.Run("относительная ссылка", func(t *testing.T) {
		h := validOfferHotel()
		h.RoomPhotoURLs = []string{"https://example.com/ok.jpg", "/bad.jpg"}
		_, err := hotel.New(h)
		require.EqualError(t, err, "RoomPhotoURLs[1]: url")
	})
}
