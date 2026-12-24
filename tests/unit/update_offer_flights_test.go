package unit_test

import (
	"context"
	"testing"
	"time"

	"api/internal/application/apperror"
	updateoffer "api/internal/application/command/update_offer"
	"api/internal/domain/money"
	"api/internal/domain/offer"
	"api/internal/domain/offer/flight"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateOffer_FlightsKeyAbsent_LeavesFlightsUntouched(t *testing.T) {
	existing := &offer.Offer{UUID: uuid.New(), AgencyID: 5, Title: "Old", Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	flightRepo := &mockOfferFlightRepo{}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	newTitle := "New title"
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Title:           &newTitle,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.False(t, flightRepo.replaceCalled, "flights key absent from the request must leave existing flights untouched")
}

func TestUpdateOffer_FlightsEmptySlice_ClearsFlights(t *testing.T) {
	existing := &offer.Offer{UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{sampleFlight("UUEE", "LFPG", time.Now())}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	empty := []updateoffer.FlightInput{}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &empty,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.True(t, flightRepo.replaceCalled)
	assert.Empty(t, flightRepo.replacedFlights)
}

func TestUpdateOffer_FlightsChanged_Replaces(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{sampleFlight("UUEE", "LFPG", base)}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	newFlights := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "EDDF", DepartureAt: base, ArrivalAt: base.Add(3 * time.Hour)}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &newFlights,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.True(t, flightRepo.replaceCalled)
	assert.Equal(t, 7, flightRepo.replacedOfferID)
}

func TestUpdateOffer_FlightsIdenticalToStored_IsNoOp(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{sampleFlight("UUEE", "LFPG", base)}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	sameFlights := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour)}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &sameFlights,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.False(t, flightRepo.replaceCalled, "identical flights must not touch the database")
}

func TestUpdateOffer_InvalidFlightStructure_ReturnsValidationError(t *testing.T) {
	existing := &offer.Offer{UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	flightMgr := flight.NewManager(&mockOfferFlightRepo{}, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	invalid := []updateoffer.FlightInput{{Price: "15000", Currency: "RUB"}}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &invalid,
		CurrentUserUUID: uuid.New(),
	})

	assert.ErrorIs(t, err, apperror.ErrValidation)
}

func TestUpdateOffer_OnlyPriceChanged_UpdatesPricesKeepsFlights(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	stored := sampleFlight("UUEE", "LFPG", base)
	stored.ID = 31
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{stored}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	repriced := []updateoffer.FlightInput{
		{Price: "17500", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour)}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &repriced,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.False(t, flightRepo.replaceCalled, "price-only change must not replace flights")
	require.True(t, flightRepo.updateDetailsCalled)
	assert.Equal(t, 7, flightRepo.updateDetailsOfferID)
	assert.Equal(t, []flight.DetailsUpdate{{FlightID: 31, Price: mustMoney("17500", money.CodeRUB), Segments: sampleSegmentDetails}}, flightRepo.updatedDetails)
}

func TestUpdateOffer_OnlyCommentChanged_UpdatesDetailsKeepsFlights(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	stored := sampleFlight("UUEE", "LFPG", base)
	stored.ID = 31
	stored.ManagerComment = "старый"
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{stored}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	recommented := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", ManagerComment: "новый", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour)}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &recommented,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.False(t, flightRepo.replaceCalled, "comment-only change must not replace flights")
	require.True(t, flightRepo.updateDetailsCalled)
	assert.Equal(t, []flight.DetailsUpdate{{FlightID: 31, Price: mustMoney("15000", money.CodeRUB), ManagerComment: "новый", Segments: sampleSegmentDetails}}, flightRepo.updatedDetails)
}

func TestUpdateOffer_ManagerCommentControlChar_ReturnsFieldError_NothingChanged(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Title: "Old", Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	flightRepo := &mockOfferFlightRepo{}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	newTitle := "New"
	invalid := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", ManagerComment: "\u001b[31m", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour)}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Title:           &newTitle,
		Flights:         &invalid,
		CurrentUserUUID: uuid.New(),
	})

	assert.ErrorIs(t, err, apperror.ErrValidation)
	fe, ok := apperror.AsFieldError(err)
	require.True(t, ok)
	assert.Equal(t, "ManagerComment", fe.Field)
	assert.Equal(t, offer.Offer{}, offers.updatedOffer)
	assert.False(t, flightRepo.replaceCalled)
	assert.False(t, flightRepo.updateDetailsCalled)
}

func TestUpdateOffer_OnlyCabinClassChanged_UpdatesDetailsKeepsFlights(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	stored := withCabinClasses(sampleFlight("UUEE", "LFPG", base), 31, flight.CabinClassEconomy)
	stored.Price = mustMoney("15000", money.CodeRUB)
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{stored}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	reclassed := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour), CabinClass: "business"}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &reclassed,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.False(t, flightRepo.replaceCalled, "class-only change must not replace flights")
	require.True(t, flightRepo.updateDetailsCalled)
	assert.Equal(t, []flight.DetailsUpdate{{
		FlightID: 31,
		Price:    mustMoney("15000", money.CodeRUB),
		Segments: []flight.SegmentDetails{{CabinClass: flight.CabinClassBusiness, AirlineID: sampleAirlineID}},
	}}, flightRepo.updatedDetails)
}

func TestUpdateOffer_CabinClassOmitted_KeepsEmptyClass_IsNoOp(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	stored := sampleFlight("UUEE", "LFPG", base)
	stored.ID = 31
	stored.Price = mustMoney("15000", money.CodeRUB)
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{stored}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	same := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour)}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &same,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.False(t, flightRepo.replaceCalled)
	assert.False(t, flightRepo.updateDetailsCalled, "no class stays no class: nothing to write")
}

func TestUpdateOffer_CabinClassInvalid_ReturnsFieldError_NothingChanged(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Title: "Old", Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	flightRepo := &mockOfferFlightRepo{}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	newTitle := "New"
	invalid := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour), CabinClass: "comfort+"}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Title:           &newTitle,
		Flights:         &invalid,
		CurrentUserUUID: uuid.New(),
	})

	assert.ErrorIs(t, err, apperror.ErrValidation)
	fe, ok := apperror.AsFieldError(err)
	require.True(t, ok)
	assert.Equal(t, "CabinClass", fe.Field)
	assert.Equal(t, offer.Offer{}, offers.updatedOffer)
	assert.False(t, flightRepo.replaceCalled)
	assert.False(t, flightRepo.updateDetailsCalled)
}

func TestUpdateOffer_OnlyFlightNumberChanged_UpdatesDetailsKeepsFlights(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	stored := withFlightNumbers(sampleFlight("UUEE", "LFPG", base), 31, "SU1234")
	stored.Price = mustMoney("15000", money.CodeRUB)
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{stored}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	renumbered := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour), FlightNumber: "su 1234"}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &renumbered,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.False(t, flightRepo.replaceCalled, "number-only change must not replace flights")
	require.True(t, flightRepo.updateDetailsCalled)
	assert.Equal(t, []flight.DetailsUpdate{{
		FlightID: 31,
		Price:    mustMoney("15000", money.CodeRUB),
		Segments: []flight.SegmentDetails{{AirlineID: sampleAirlineID, FlightNumber: "su 1234"}},
	}}, flightRepo.updatedDetails)
}

func TestUpdateOffer_FlightNumberOmitted_KeepsEmptyNumber_IsNoOp(t *testing.T) {
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	offers := &mockOfferRepo{findByUUIDOffer: existing}
	mgr := offer.NewManager(offers, &mockAgencyRepo{})
	stored := sampleFlight("UUEE", "LFPG", base)
	stored.ID = 31
	stored.Price = mustMoney("15000", money.CodeRUB)
	flightRepo := &mockOfferFlightRepo{findByOfferIDFlights: []flight.Flight{stored}}
	flightMgr := flight.NewManager(flightRepo, &mockAirportRepo{}, &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})

	same := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "LFPG", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour)}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{
		UUID:            existing.UUID,
		Flights:         &same,
		CurrentUserUUID: uuid.New(),
	})

	require.NoError(t, err)
	assert.False(t, flightRepo.replaceCalled)
	assert.False(t, flightRepo.updateDetailsCalled, "no number stays no number: nothing to write")
}

func TestUpdateOffer_ChronologyInvalidByRealMoments_ReturnsValidationError(t *testing.T) {
	existing := &offer.Offer{ID: 7, UUID: uuid.New(), AgencyID: 5, Status: offer.StatusDraft}
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: existing}, &mockAgencyRepo{})
	flightRepo := &mockOfferFlightRepo{}
	flightMgr := flight.NewManager(flightRepo, tzAirports(), &mockAirlineRepo{})
	h := updateoffer.NewHandler(mgr, flightMgr, nil, agentUserFinder(5), noopTxManager{})
	dep := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)

	flights := []updateoffer.FlightInput{
		{Price: "15000", Currency: "RUB", Segments: []updateoffer.FlightSegmentInput{{AirlineID: sampleAirlineID, DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "USSS", DepartureAt: dep, ArrivalAt: dep.Add(time.Hour)}}},
	}
	_, err := h.Handle(context.Background(), updateoffer.Command{UUID: existing.UUID, Flights: &flights, CurrentUserUUID: uuid.New()})

	assert.ErrorIs(t, err, apperror.ErrValidation)
	assert.ErrorContains(t, err, flight.ErrSegmentChronologyInvalid.Error())
	assert.False(t, flightRepo.replaceCalled)
}
