package application_test

import (
	"context"

	"api/internal/domain/offer/hotel"
)

type stubOfferHotelFinder struct {
	hotels []hotel.Hotel
}

func (f stubOfferHotelFinder) FindByOfferID(context.Context, int) ([]hotel.Hotel, error) {
	return f.hotels, nil
}
