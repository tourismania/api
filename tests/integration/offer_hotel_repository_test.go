package integration_test

import (
	"context"
	"errors"
	"testing"
	"time"

	directory "api/internal/domain/hotel"
	"api/internal/domain/money"
	"api/internal/domain/offer"
	"api/internal/domain/offer/hotel"
	"api/internal/infrastructure/persistence/postgres/db"
	pgrepo "api/internal/infrastructure/persistence/postgres/repository"
	pgtxmanager "api/internal/infrastructure/persistence/postgres/txmanager"

	"github.com/stretchr/testify/require"
)

func TestOfferHotelRepository_RoundTripReorderAndRollback(t *testing.T) {
	ctx := context.Background()
	pool := newOfferFlightTestPool(t)
	q := db.New(pool)
	agencyID, userID := seedAgencyAndUser(t, pgrepo.NewAgencyRepository(q), pgrepo.NewUserRepository(q))
	offerID, err := pgrepo.NewOfferRepository(q).Store(ctx, newTestOffer(agencyID, userID, offer.StatusDraft))
	require.NoError(t, err)
	dir := pgrepo.NewHotelRepository(q)
	repo := pgrepo.NewOfferHotelRepository(q)
	tx := pgtxmanager.New(pool)
	manager := hotel.NewManager(repo, dir)
	price, err := money.Parse("45000.50", "RUB")
	require.NoError(t, err)
	fee, err := money.Parse("15", "USD")
	require.NoError(t, err)
	first := hotel.Hotel{
		OfferID: offerID, Name: "Отель", Stars: 0, Address: "Адрес",
		Description: "Описание\n  ", RoomName: "Номер", RoomDescription: "Вид на море",
		ManagerComment: "Для семьи", CheckIn: time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC),
		CheckOut: time.Date(2026, 5, 17, 0, 0, 0, 0, time.UTC), Price: price, ServiceFee: &fee,
		PhotoURLs:     []string{"https://example.com/1.jpg", "https://example.com/2.jpg"},
		RoomPhotoURLs: []string{"https://example.com/room.jpg"},
	}
	second := first
	second.Name, second.ServiceFee, second.Position = "Второй", nil, 1
	newFor := func(h hotel.Hotel) hotel.Input {
		return hotel.Input{
			Hotel: h, NewHotel: &directory.Hotel{Name: h.Name + " справочник", Stars: 4},
			NewRoomCategory: &directory.RoomCategory{Name: "Standard"},
		}
	}
	require.NoError(t, tx.WithinTx(ctx, func(txCtx context.Context) error {
		return manager.SaveForOffer(txCtx, offerID, agencyID, []hotel.Input{newFor(first), newFor(second)})
	}))
	rows, err := repo.FindByOfferID(ctx, offerID)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	for i, expected := range []hotel.Hotel{first, second} {
		row := rows[i]
		require.Positive(t, row.ID)
		require.Positive(t, row.HotelID)
		require.Positive(t, row.RoomCategoryID)
		expected.ID, expected.HotelID, expected.RoomCategoryID = row.ID, row.HotelID, row.RoomCategoryID
		require.Equal(t, expected, row)
	}

	require.NoError(t, tx.WithinTx(ctx, func(txCtx context.Context) error {
		return manager.SaveForOffer(txCtx, offerID, agencyID, []hotel.Input{{Hotel: rows[1]}, {Hotel: rows[0]}})
	}))
	reordered, err := repo.FindByOfferID(ctx, offerID)
	require.NoError(t, err)
	require.Equal(t, []int{rows[1].ID, rows[0].ID}, []int{reordered[0].ID, reordered[1].ID})

	rollback := errors.New("откат тестовой транзакции")
	third := first
	third.Name = "Откат"
	require.ErrorIs(t, tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := manager.SaveForOffer(txCtx, offerID, agencyID, []hotel.Input{newFor(third)}); err != nil {
			return err
		}
		return rollback
	}), rollback)
	lookup, err := dir.Search(ctx, directory.Filter{AgencyID: agencyID, Search: third.Name, Limit: 10})
	require.NoError(t, err)
	require.Empty(t, lookup.Hotels)
	actual, err := repo.FindByOfferID(ctx, offerID)
	require.NoError(t, err)
	require.Equal(t, reordered, actual)
}
