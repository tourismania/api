package unit_test

import (
	"testing"

	"api/internal/application/apperror"
	"api/internal/application/helpers"

	"github.com/stretchr/testify/require"
)

func validOfferHotelInput() helpers.OfferHotelInput {
	h := validOfferHotel()
	return helpers.OfferHotelInput{
		Name: h.Name, Stars: h.Stars, CheckIn: h.CheckIn, CheckOut: h.CheckOut,
		Price: "45000", Currency: "RUB",
		NewHotel:        &helpers.NewHotelInput{Name: " Справочник ", Stars: 4},
		NewRoomCategory: &helpers.NewRoomCategoryInput{Name: "Suite"},
	}
}

func TestBuildOfferHotels_ParsesPricesAndDirectoryDrafts(t *testing.T) {
	h := validOfferHotelInput()
	h.ServiceFee, h.ServiceFeeCurrency = "15", "USD"
	got, err := helpers.BuildOfferHotels([]helpers.OfferHotelInput{h, validOfferHotelInput()})
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, "45000.00", got[0].Hotel.Price.String())
	require.Equal(t, "15.00", got[0].Hotel.ServiceFee.String())
	require.Equal(t, "USD", got[0].Hotel.ServiceFee.Currency.Code)
	require.Nil(t, got[1].Hotel.ServiceFee)
	require.Equal(t, "Справочник", got[0].NewHotel.Name)
	require.Equal(t, "Suite", got[0].NewRoomCategory.Name)
}

func TestBuildOfferHotels_ReturnsFieldErrors(t *testing.T) {
	for _, tt := range []struct {
		field, rule string
		change      func(*helpers.OfferHotelInput)
	}{
		{"Price", "money", func(h *helpers.OfferHotelInput) { h.Price = "-1" }},
		{"Currency", "currency", func(h *helpers.OfferHotelInput) { h.Currency = "XXX" }},
		{"ServiceFeeCurrency", "required_with", func(h *helpers.OfferHotelInput) { h.ServiceFee = "1" }},
		{"ServiceFee", "required_with", func(h *helpers.OfferHotelInput) { h.ServiceFeeCurrency = "USD" }},
		{"ServiceFee", "money", func(h *helpers.OfferHotelInput) { h.ServiceFee, h.ServiceFeeCurrency = "1,2", "USD" }},
		{"RoomPhotoURLs[0]", "url", func(h *helpers.OfferHotelInput) { h.RoomPhotoURLs = []string{"relative"} }},
	} {
		t.Run(tt.field+"/"+tt.rule, func(t *testing.T) {
			h := validOfferHotelInput()
			tt.change(&h)
			_, err := helpers.BuildOfferHotels([]helpers.OfferHotelInput{h})
			field, ok := apperror.AsFieldError(err)
			require.True(t, ok)
			require.Equal(t, tt.field, field.Field)
			require.Equal(t, tt.rule, field.Rule)
		})
	}
}
