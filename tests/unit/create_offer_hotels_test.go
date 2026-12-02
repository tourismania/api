package unit_test

import (
	"context"
	"testing"

	"api/internal/application/apperror"
	createoffer "api/internal/application/command/create_offer"
	"api/internal/application/helpers"
	"api/internal/domain/offer"
	"api/internal/domain/offer/hotel"

	"github.com/stretchr/testify/require"
)

func TestCreateOffer_InvalidHotelDoesNotWrite(t *testing.T) {
	offers := &mockOfferRepo{storeID: 1}
	mgr := offer.NewManager(offers, &mockAgencyRepo{findByIDAgency: activeAgency(5)})
	hotels := &offerHotelRepositoryFake{}
	handler := createoffer.NewHandler(mgr, noFlightManager(), hotel.NewManager(hotels, nil), agentUserFinder(5), noopTxManager{})
	invalid := validOfferHotelInput()
	invalid.CheckOut = invalid.CheckIn
	_, err := handler.Handle(context.Background(), createoffer.Command{
		Title: "Тур", Status: offer.StatusDraft, Hotels: []helpers.OfferHotelInput{invalid},
	})
	require.ErrorIs(t, err, apperror.ErrValidation)
	require.Zero(t, offers.storedOffer)
	require.Zero(t, hotels.reads)
}
