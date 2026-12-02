package unit_test

import (
	"api/internal/domain/money"
	"api/internal/domain/offer/hotel"
	"context"
	"testing"

	getpublishedoffer "api/internal/application/query/get_published_offer"
	"api/internal/domain/offer"
	"api/internal/domain/offer/flight"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubOfferFinder is a hand-written test double for the
// getpublishedoffer.OfferFinder port.
type stubOfferFinder struct {
	offer *offer.Offer
	err   error
}

func (s stubOfferFinder) FindByUUID(_ context.Context, _ uuid.UUID) (*offer.Offer, error) {
	return s.offer, s.err
}

func TestGetPublishedOffer_Published_Visible(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusPublished}
	h := getpublishedoffer.NewHandler(stubOfferFinder{offer: o}, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{})

	res, err := h.Handle(context.Background(), getpublishedoffer.Query{UUID: o.UUID})

	require.NoError(t, err)
	assert.Equal(t, o.UUID, res.UUID)
	assert.Equal(t, o.AgencyID, res.AgencyID)
}

func TestGetPublishedOffer_Draft_NotFound(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusDraft}
	h := getpublishedoffer.NewHandler(stubOfferFinder{offer: o}, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{})

	_, err := h.Handle(context.Background(), getpublishedoffer.Query{UUID: o.UUID})

	assert.ErrorIs(t, err, offer.ErrNotFound)
}

func TestGetPublishedOffer_Ready_NotFound(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusReady}
	h := getpublishedoffer.NewHandler(stubOfferFinder{offer: o}, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{})

	_, err := h.Handle(context.Background(), getpublishedoffer.Query{UUID: o.UUID})

	assert.ErrorIs(t, err, offer.ErrNotFound)
}

func TestGetPublishedOffer_NotFound_ReturnsErrOfferNotFound(t *testing.T) {
	h := getpublishedoffer.NewHandler(stubOfferFinder{offer: nil}, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{})

	_, err := h.Handle(context.Background(), getpublishedoffer.Query{UUID: uuid.New()})

	assert.ErrorIs(t, err, offer.ErrNotFound)
}

func TestGetPublishedOffer_SegmentCabinClass_ReturnedIncludingEmpty(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusPublished}
	h := getpublishedoffer.NewHandler(stubOfferFinder{offer: o}, stubFlightFinder{flights: []flight.Flight{cabinClassFlight()}}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{})

	res, err := h.Handle(context.Background(), getpublishedoffer.Query{UUID: o.UUID})

	require.NoError(t, err)
	require.Len(t, res.Flights, 1)
	require.Len(t, res.Flights[0].Segments, 2)
	assert.Equal(t, "business", res.Flights[0].Segments[0].CabinClass)
	assert.Equal(t, "", res.Flights[0].Segments[1].CabinClass)
}

func TestGetPublishedOffer_SegmentFlightNumber_ReturnedIncludingEmpty(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusPublished}
	h := getpublishedoffer.NewHandler(stubOfferFinder{offer: o}, stubFlightFinder{flights: []flight.Flight{flightNumberFlight()}}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{})

	res, err := h.Handle(context.Background(), getpublishedoffer.Query{UUID: o.UUID})

	require.NoError(t, err)
	require.Len(t, res.Flights, 1)
	require.Len(t, res.Flights[0].Segments, 2)
	assert.Equal(t, "su 1234", res.Flights[0].Segments[0].FlightNumber)
	assert.Equal(t, "", res.Flights[0].Segments[1].FlightNumber)
}

func TestGetPublishedOffer_ProjectsOwnHotelFields(t *testing.T) {
	o := &offer.Offer{ID: 1, UUID: uuid.New(), AgencyID: 7, Status: offer.StatusPublished}
	h := validOfferHotel()
	h.ID, h.HotelID, h.RoomCategoryID = 9, 10, 11
	h.Address = "Адрес оффера"
	price, err := money.Parse("45000", "RUB")
	require.NoError(t, err)
	fee, err := money.Parse("15", "USD")
	require.NoError(t, err)
	h.Price, h.ServiceFee = price, &fee
	positions := stubOfferHotelFinder{hotels: []hotel.Hotel{h}}
	handler := getpublishedoffer.NewHandler(stubOfferFinder{offer: o}, stubFlightFinder{}, positions, &mockAirlineRepo{}, &mockAirportRepo{})
	got, err := handler.Handle(context.Background(), getpublishedoffer.Query{UUID: o.UUID})
	require.NoError(t, err)
	require.Len(t, got.Hotels, 1)
	row := got.Hotels[0]
	require.Equal(t, h.ID, row.ID)
	require.Equal(t, h.HotelID, row.HotelID)
	require.Equal(t, h.RoomCategoryID, row.RoomCategoryID)
	require.Equal(t, "Адрес оффера", row.Address)
	require.Zero(t, row.Stars)
	require.Equal(t, "45000.00", row.Price)
	require.Equal(t, "15.00", *row.ServiceFee)
	require.Equal(t, "USD", *row.ServiceFeeCurrency)
	require.Equal(t, []string{}, row.PhotoURLs)
}
