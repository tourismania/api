package unit_test

import (
	"context"
	"testing"

	updateoffer "api/internal/application/command/update_offer"
	"api/internal/application/helpers"
	"api/internal/domain/offer"
	"api/internal/domain/offer/hotel"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUpdateOffer_NilHotelsLeavesHotelsAndEmptyClearsWithoutFlightWrite(t *testing.T) {
	existing := &offer.Offer{ID: 31, UUID: uuid.New(), AgencyID: 5, Title: "Тур", Status: offer.StatusDraft}
	mgr := offer.NewManager(&mockOfferRepo{findByUUIDOffer: existing}, &mockAgencyRepo{})
	hotels := &offerHotelRepositoryFake{saved: []hotel.Hotel{{ID: 1}}}
	handler := updateoffer.NewHandler(mgr, nil, hotel.NewManager(hotels, nil), agentUserFinder(5), noopTxManager{})

	_, err := handler.Handle(context.Background(), updateoffer.Command{UUID: existing.UUID})
	require.NoError(t, err)
	require.Zero(t, hotels.reads)

	empty := []helpers.OfferHotelInput{}
	_, err = handler.Handle(context.Background(), updateoffer.Command{UUID: existing.UUID, Hotels: &empty})
	require.NoError(t, err)
	require.Equal(t, []int{1}, hotels.deleted)
}
