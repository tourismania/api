package unit_test

import (
	"api/internal/domain/money"
	"api/internal/domain/offer/hotel"
	"context"
	"testing"
	"time"

	"api/internal/application/apperror"
	getoffer "api/internal/application/query/get_offer"
	"api/internal/domain/offer"
	"api/internal/domain/offer/flight"
	"api/internal/domain/user"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubUserFinder is a hand-written test double for the domain
// user.Repository port, shared by tests that resolve the
// acting principal from its uuid via user.NewFinder. Store is a
// no-op: these tests only ever exercise the read path.
type stubUserFinder struct {
	record *user.Record
	err    error
}

func (s stubUserFinder) FindByUuid(_ context.Context, _ uuid.UUID) (*user.Record, error) {
	return s.record, s.err
}

func (s stubUserFinder) Store(_ context.Context, _ user.User, _ string) (*int, error) {
	return nil, nil
}

func userRecordWithAgency(agencyID int) *user.Finder {
	return user.NewFinder(stubUserFinder{record: &user.Record{ID: 1, AgencyID: agencyID}})
}

func noUserFound() *user.Finder {
	return user.NewFinder(stubUserFinder{record: nil})
}

func TestGetOffer_MatchingAgency_SeesDraftOffer(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusDraft}
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: o}, &mockAgencyRepo{})
	h := getoffer.NewHandler(mgr, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{}, userRecordWithAgency(7))

	res, err := h.Handle(context.Background(), getoffer.Query{
		UUID: o.UUID,
	})

	require.NoError(t, err)
	assert.Equal(t, o.UUID, res.UUID)
}

func TestGetOffer_MatchingAgency_SeesPublishedOffer(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusPublished}
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: o}, &mockAgencyRepo{})
	h := getoffer.NewHandler(mgr, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{}, userRecordWithAgency(7))

	res, err := h.Handle(context.Background(), getoffer.Query{
		UUID: o.UUID,
	})

	require.NoError(t, err)
	assert.Equal(t, o.UUID, res.UUID)
}

func TestGetOffer_DifferentAgency_DraftOffer_NotFound(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusDraft}
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: o}, &mockAgencyRepo{})
	h := getoffer.NewHandler(mgr, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{}, userRecordWithAgency(1))

	_, err := h.Handle(context.Background(), getoffer.Query{
		UUID: o.UUID,
	})

	assert.ErrorIs(t, err, apperror.ErrNotFound)
}

func TestGetOffer_DifferentAgency_PublishedOffer_StillNotFound(t *testing.T) {
	// 1 user = 1 agency: even a published offer of another agency is
	// invisible on the private endpoint — get_published_offer serves
	// cross-agency published reads separately, with no identity at all.
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusPublished}
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: o}, &mockAgencyRepo{})
	h := getoffer.NewHandler(mgr, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{}, userRecordWithAgency(1))

	_, err := h.Handle(context.Background(), getoffer.Query{
		UUID: o.UUID,
	})

	assert.ErrorIs(t, err, apperror.ErrNotFound)
}

func TestGetOffer_NotFound_ReturnsErrNotFound(t *testing.T) {
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: nil}, &mockAgencyRepo{})
	h := getoffer.NewHandler(mgr, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{}, userRecordWithAgency(1))

	_, err := h.Handle(context.Background(), getoffer.Query{
		UUID: uuid.New(),
	})

	assert.ErrorIs(t, err, apperror.ErrNotFound)
}

func TestGetOffer_ActorNotFound_ReturnsErrUnauthenticated(t *testing.T) {
	mgr := offer.NewManager(&mockOfferRepo{}, &mockAgencyRepo{})
	h := getoffer.NewHandler(mgr, stubFlightFinder{}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{}, noUserFound())

	_, err := h.Handle(context.Background(), getoffer.Query{
		UUID: uuid.New(),
	})

	assert.ErrorIs(t, err, apperror.ErrUnauthenticated)
}

// cabinClassFlight — сохранённый перелёт из двух сегментов: первый в
// бизнесе, у второго класс неизвестен.
func cabinClassFlight() flight.Flight {
	f := withCabinClasses(twoSegmentFlight(time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)), 11, flight.CabinClassBusiness)
	return f
}

// flightNumberFlight — сохранённый перелёт из двух сегментов: у первого номер
// рейса в произвольном написании, у второго номер неизвестен.
func flightNumberFlight() flight.Flight {
	return withFlightNumbers(twoSegmentFlight(time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)), 11, "su 1234")
}

func TestGetOffer_SegmentFlightNumber_ReturnedIncludingEmpty(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusDraft}
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: o}, &mockAgencyRepo{})
	h := getoffer.NewHandler(mgr, stubFlightFinder{flights: []flight.Flight{flightNumberFlight()}}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{}, userRecordWithAgency(7))

	res, err := h.Handle(context.Background(), getoffer.Query{UUID: o.UUID})

	require.NoError(t, err)
	require.Len(t, res.Flights, 1)
	require.Len(t, res.Flights[0].Segments, 2)
	assert.Equal(t, "su 1234", res.Flights[0].Segments[0].FlightNumber)
	assert.Equal(t, "", res.Flights[0].Segments[1].FlightNumber)
}

func TestGetOffer_SegmentCabinClass_ReturnedIncludingEmpty(t *testing.T) {
	o := &offer.Offer{UUID: uuid.New(), AgencyID: 7, Status: offer.StatusDraft}
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: o}, &mockAgencyRepo{})
	h := getoffer.NewHandler(mgr, stubFlightFinder{flights: []flight.Flight{cabinClassFlight()}}, stubOfferHotelFinder{}, &mockAirlineRepo{}, &mockAirportRepo{}, userRecordWithAgency(7))

	res, err := h.Handle(context.Background(), getoffer.Query{UUID: o.UUID})

	require.NoError(t, err)
	require.Len(t, res.Flights, 1)
	require.Len(t, res.Flights[0].Segments, 2)
	assert.Equal(t, "business", res.Flights[0].Segments[0].CabinClass)
	assert.Equal(t, "", res.Flights[0].Segments[1].CabinClass)
}

func TestGetOffer_ProjectsOwnHotelFields(t *testing.T) {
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
	handler := getoffer.NewHandler(offer.NewManager(&mockOfferRepo{findByUUIDOffer: o}, &mockAgencyRepo{}), stubFlightFinder{}, positions, &mockAirlineRepo{}, &mockAirportRepo{}, userRecordWithAgency(7))
	got, err := handler.Handle(context.Background(), getoffer.Query{UUID: o.UUID, CurrentUserUUID: uuid.New()})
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
