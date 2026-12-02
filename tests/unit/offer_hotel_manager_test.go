package unit_test

import (
	"context"
	"testing"

	directory "api/internal/domain/hotel"
	"api/internal/domain/offer/hotel"

	"github.com/stretchr/testify/require"
)

type offerHotelRepositoryFake struct {
	saved, inserted, updated []hotel.Hotel
	deleted                  []int
	reads                    int
}

func (f *offerHotelRepositoryFake) FindByOfferID(context.Context, int) ([]hotel.Hotel, error) {
	f.reads++
	return f.saved, nil
}

func (f *offerHotelRepositoryFake) Insert(_ context.Context, h hotel.Hotel) error {
	f.inserted = append(f.inserted, h)
	return nil
}

func (f *offerHotelRepositoryFake) Update(_ context.Context, h hotel.Hotel) error {
	f.updated = append(f.updated, h)
	return nil
}

func (f *offerHotelRepositoryFake) Delete(_ context.Context, _ int, ids []int) error {
	f.deleted = append(f.deleted, ids...)
	return nil
}

type offerHotelDirectoryFake struct {
	directory.Repository
	hotels          []directory.Hotel
	categories      []directory.RoomCategory
	addedHotels     []directory.Hotel
	addedCategories []directory.RoomCategory
}

func (f *offerHotelDirectoryFake) FindByIDsAndAgency(_ context.Context, ids []int, agencyID int) ([]directory.Hotel, error) {
	var matches []directory.Hotel
	for _, h := range f.hotels {
		for _, id := range ids {
			if h.ID == id && h.AgencyID == agencyID {
				matches = append(matches, h)
			}
		}
	}
	return matches, nil
}

func (f *offerHotelDirectoryFake) FindRoomCategoriesByIDs(_ context.Context, ids []int) ([]directory.RoomCategory, error) {
	var matches []directory.RoomCategory
	for _, c := range f.categories {
		for _, id := range ids {
			if c.ID == id {
				matches = append(matches, c)
			}
		}
	}
	return matches, nil
}

func (f *offerHotelDirectoryFake) ListRoomCategories(_ context.Context, hotelID int) ([]directory.RoomCategory, error) {
	var matches []directory.RoomCategory
	for _, c := range f.categories {
		if c.HotelID == hotelID {
			matches = append(matches, c)
		}
	}
	return matches, nil
}

func (f *offerHotelDirectoryFake) Insert(_ context.Context, h directory.Hotel) (int, error) {
	f.addedHotels = append(f.addedHotels, h)
	return 100, nil
}

func (f *offerHotelDirectoryFake) InsertRoomCategory(_ context.Context, c directory.RoomCategory) (int, error) {
	f.addedCategories = append(f.addedCategories, c)
	return 100 + len(f.addedCategories), nil
}

func TestOfferHotelManager_MatchesIDsAndCreatesDirectoryRecords(t *testing.T) {
	repo := &offerHotelRepositoryFake{saved: []hotel.Hotel{
		{ID: 1, HotelID: 5, RoomCategoryID: 10},
		{ID: 2, HotelID: 5, RoomCategoryID: 10},
		{ID: 3, HotelID: 5, RoomCategoryID: 10},
	}}
	dir := &offerHotelDirectoryFake{hotels: []directory.Hotel{{ID: 5, AgencyID: 1}}}
	m := hotel.NewManager(repo, dir)
	require.NoError(t, m.SaveForOffer(context.Background(), 31, 1, []hotel.Input{
		{Hotel: repo.saved[1]},
		{NewHotel: &directory.Hotel{Name: "Отель"}, NewRoomCategory: &directory.RoomCategory{Name: "Suite"}},
		{Hotel: repo.saved[0], NewRoomCategory: &directory.RoomCategory{Name: "Deluxe"}},
	}))
	require.Equal(t, []int{3}, repo.deleted)
	require.Len(t, repo.updated, 2)
	require.Equal(t, 2, repo.updated[0].ID)
	require.Equal(t, 0, repo.updated[0].Position)
	require.Equal(t, 1, repo.updated[1].ID)
	require.Equal(t, 2, repo.updated[1].Position)
	require.Equal(t, 102, repo.updated[1].RoomCategoryID)
	require.Len(t, repo.inserted, 1)
	require.Equal(t, 31, repo.inserted[0].OfferID)
	require.Equal(t, 1, repo.inserted[0].Position)
	require.Equal(t, 100, repo.inserted[0].HotelID)
	require.Equal(t, 101, repo.inserted[0].RoomCategoryID)
	require.Equal(t, 1, dir.addedHotels[0].AgencyID)
	require.Equal(t, 100, dir.addedCategories[0].HotelID)
	require.Equal(t, 5, dir.addedCategories[1].HotelID)
}

func TestOfferHotelManager_InvalidSetMakesNoWrites(t *testing.T) {
	existing := hotel.Input{Hotel: hotel.Hotel{ID: 1, HotelID: 5, RoomCategoryID: 10}}
	category := func(name string) hotel.Input {
		return hotel.Input{Hotel: hotel.Hotel{HotelID: 5}, NewRoomCategory: &directory.RoomCategory{Name: name}}
	}
	for _, tt := range []struct {
		name   string
		inputs []hotel.Input
		err    error
	}{
		{"чужой отель", []hotel.Input{{Hotel: hotel.Hotel{HotelID: 7, RoomCategoryID: 11}}}, hotel.ErrHotelNotFound},
		{"неизвестный отель", []hotel.Input{{Hotel: hotel.Hotel{HotelID: 8, RoomCategoryID: 11}}}, hotel.ErrHotelNotFound},
		{"категория другого отеля", []hotel.Input{{Hotel: hotel.Hotel{HotelID: 5, RoomCategoryID: 11}}}, hotel.ErrRoomCategoryNotFound},
		{"старая категория нового отеля", []hotel.Input{{Hotel: hotel.Hotel{RoomCategoryID: 10}, NewHotel: &directory.Hotel{}}}, hotel.ErrRoomCategoryNotFound},
		{"чужая или неизвестная позиция", []hotel.Input{{Hotel: hotel.Hotel{ID: 99}}}, hotel.ErrOfferHotelNotFound},
		{"повтор позиции", []hotel.Input{existing, existing}, hotel.ErrDuplicateOfferHotelID},
		{"занятое название", []hotel.Input{category("STANDARD")}, directory.ErrRoomCategoryNameTaken},
		{"повтор названия", []hotel.Input{category("Suite"), category("SUITE")}, directory.ErrRoomCategoryNameTaken},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &offerHotelRepositoryFake{saved: []hotel.Hotel{existing.Hotel}}
			dir := &offerHotelDirectoryFake{
				hotels:     []directory.Hotel{{ID: 5, AgencyID: 1}, {ID: 7, AgencyID: 2}},
				categories: []directory.RoomCategory{{ID: 10, HotelID: 5, Name: "Standard"}, {ID: 11, HotelID: 7}},
			}
			err := hotel.NewManager(repo, dir).SaveForOffer(context.Background(), 31, 1, tt.inputs)
			require.ErrorIs(t, err, tt.err)
			require.Empty(t, repo.inserted)
			require.Empty(t, repo.updated)
			require.Empty(t, repo.deleted)
			require.Empty(t, dir.addedHotels)
			require.Empty(t, dir.addedCategories)
		})
	}
}
