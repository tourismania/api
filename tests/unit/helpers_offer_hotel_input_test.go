package unit_test

import (
	"testing"

	"api/internal/application/apperror"
	"api/internal/application/helpers"
	"api/internal/application/offerhotel"

	"github.com/stretchr/testify/require"
)

func validOfferHotelInput() offerhotel.Input {
	h := validOfferHotel()
	return offerhotel.Input{
		Name: h.Name, Stars: h.Stars, CheckIn: h.CheckIn, CheckOut: h.CheckOut,
		Price: "45000", Currency: "RUB",
		NewHotel:        &offerhotel.NewHotelInput{Name: " Справочник ", Stars: 4},
		NewRoomCategory: &offerhotel.NewRoomCategoryInput{Name: "Suite"},
	}
}

func TestBuildOfferHotels_ParsesPricesAndDirectoryDrafts(t *testing.T) {
	h := validOfferHotelInput()
	h.ServiceFee, h.ServiceFeeCurrency = "15", "USD"
	got, err := helpers.BuildOfferHotels([]offerhotel.Input{h, validOfferHotelInput()})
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
		change      func(*offerhotel.Input)
	}{
		{"Price", "money", func(h *offerhotel.Input) { h.Price = "-1" }},
		{"Currency", "currency", func(h *offerhotel.Input) { h.Currency = "XXX" }},
		{"ServiceFeeCurrency", "required_with", func(h *offerhotel.Input) { h.ServiceFee = "1" }},
		{"ServiceFee", "required_with", func(h *offerhotel.Input) { h.ServiceFeeCurrency = "USD" }},
		{"ServiceFee", "money", func(h *offerhotel.Input) { h.ServiceFee, h.ServiceFeeCurrency = "1,2", "USD" }},
		{"RoomPhotoURLs[0]", "url", func(h *offerhotel.Input) { h.RoomPhotoURLs = []string{"relative"} }},
	} {
		t.Run(tt.field+"/"+tt.rule, func(t *testing.T) {
			h := validOfferHotelInput()
			tt.change(&h)
			_, err := helpers.BuildOfferHotels([]offerhotel.Input{h})
			field, ok := apperror.AsFieldError(err)
			require.True(t, ok)
			require.Equal(t, tt.field, field.Field)
			require.Equal(t, tt.rule, field.Rule)
		})
	}
}
