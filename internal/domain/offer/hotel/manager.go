package hotel

import (
	"context"
	"strings"

	directory "api/internal/domain/hotel"
)

// Input содержит проверенные поля позиции и, при необходимости, новые
// записи справочника. Нулевой ID позиции означает добавление.
type Input struct {
	Hotel           Hotel
	NewHotel        *directory.Hotel
	NewRoomCategory *directory.RoomCategory
}

// Manager приводит сохранённые позиции к набору из запроса.
type Manager struct {
	positions Repository
	directory directory.Repository
}

// NewManager подключает хранилища позиций и справочника.
func NewManager(positions Repository, hotels directory.Repository) *Manager {
	return &Manager{positions: positions, directory: hotels}
}

// SaveForOffer сохраняет полный набор позиций. Вызывается в транзакции
// оффера после записи его строки, которая сериализует обновления набора.
func (m *Manager) SaveForOffer(ctx context.Context, offerID, agencyID int, inputs []Input) error {
	existing, err := m.positions.FindByOfferID(ctx, offerID)
	if err != nil {
		return err
	}

	saved := make(map[int]Hotel, len(existing))
	for _, h := range existing {
		saved[h.ID] = h
	}
	seen := make(map[int]bool, len(inputs))
	for _, input := range inputs {
		id := input.Hotel.ID
		if id == 0 {
			continue
		}
		if _, ok := saved[id]; !ok {
			return ErrOfferHotelNotFound
		}
		if seen[id] {
			return ErrDuplicateOfferHotelID
		}
		seen[id] = true
	}

	if err := m.checkReferences(ctx, agencyID, inputs, saved); err != nil {
		return err
	}

	for position, input := range inputs {
		h := input.Hotel
		h.OfferID = offerID
		h.Position = position
		if input.NewHotel != nil {
			newHotel := *input.NewHotel
			newHotel.AgencyID = agencyID
			h.HotelID, err = m.directory.Insert(ctx, newHotel)
			if err != nil {
				return err
			}
		}
		if input.NewRoomCategory != nil {
			category := *input.NewRoomCategory
			category.HotelID = h.HotelID
			h.RoomCategoryID, err = m.directory.InsertRoomCategory(ctx, category)
			if err != nil {
				return err
			}
		}
		if h.ID == 0 {
			err = m.positions.Insert(ctx, h)
		} else {
			err = m.positions.Update(ctx, h)
		}
		if err != nil {
			return err
		}
	}

	var deleted []int
	for _, h := range existing {
		if !seen[h.ID] {
			deleted = append(deleted, h.ID)
		}
	}
	if len(deleted) > 0 {
		return m.positions.Delete(ctx, offerID, deleted)
	}
	return nil
}

func (m *Manager) checkReferences(ctx context.Context, agencyID int, inputs []Input, saved map[int]Hotel) error {
	var hotelIDs, categoryIDs []int
	for _, input := range inputs {
		if sameReference(input, saved) {
			continue
		}
		if input.NewHotel == nil {
			hotelIDs = append(hotelIDs, input.Hotel.HotelID)
		} else if input.NewRoomCategory == nil {
			return ErrRoomCategoryNotFound
		}
		if input.NewRoomCategory == nil {
			categoryIDs = append(categoryIDs, input.Hotel.RoomCategoryID)
		}
	}

	hotels := make(map[int]bool, len(hotelIDs))
	if len(hotelIDs) > 0 {
		found, err := m.directory.FindByIDsAndAgency(ctx, hotelIDs, agencyID)
		if err != nil {
			return err
		}
		for _, h := range found {
			hotels[h.ID] = true
		}
	}
	categories := make(map[int]int, len(categoryIDs))
	if len(categoryIDs) > 0 {
		found, err := m.directory.FindRoomCategoriesByIDs(ctx, categoryIDs)
		if err != nil {
			return err
		}
		for _, c := range found {
			categories[c.ID] = c.HotelID
		}
	}

	namesByHotel := make(map[int]map[string]bool)
	for _, input := range inputs {
		if sameReference(input, saved) || input.NewHotel != nil {
			continue
		}
		h := input.Hotel
		if !hotels[h.HotelID] {
			return ErrHotelNotFound
		}
		if input.NewRoomCategory == nil {
			if categories[h.RoomCategoryID] != h.HotelID {
				return ErrRoomCategoryNotFound
			}
			continue
		}

		names, ok := namesByHotel[h.HotelID]
		if !ok {
			found, err := m.directory.ListRoomCategories(ctx, h.HotelID)
			if err != nil {
				return err
			}
			names = make(map[string]bool, len(found)+1)
			for _, c := range found {
				names[strings.ToLower(c.Name)] = true
			}
			namesByHotel[h.HotelID] = names
		}
		name := strings.ToLower(input.NewRoomCategory.Name)
		if names[name] {
			return directory.ErrRoomCategoryNameTaken
		}
		names[name] = true
	}
	return nil
}

func sameReference(input Input, saved map[int]Hotel) bool {
	h, ok := saved[input.Hotel.ID]
	return ok && input.NewHotel == nil && input.NewRoomCategory == nil &&
		h.HotelID == input.Hotel.HotelID && h.RoomCategoryID == input.Hotel.RoomCategoryID
}
