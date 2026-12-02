package repository

import (
	"context"
	"fmt"

	"api/internal/domain/offer/hotel"
	"api/internal/infrastructure/persistence/postgres/db"
	"api/internal/infrastructure/persistence/postgres/mapper"
)

var _ hotel.Repository = (*OfferHotelRepository)(nil)

// OfferHotelRepository хранит собственные поля отелей оффера в PostgreSQL.
type OfferHotelRepository struct {
	queries *db.Queries
}

// NewOfferHotelRepository подключает слой запросов.
func NewOfferHotelRepository(queries *db.Queries) *OfferHotelRepository {
	return &OfferHotelRepository{queries: queries}
}

// FindByOfferID читает позиции оффера по сохранённому порядку.
func (r *OfferHotelRepository) FindByOfferID(ctx context.Context, offerID int) ([]hotel.Hotel, error) {
	rows, err := queriesFor(ctx, r.queries).ListOfferHotelsByOfferID(ctx, int32(offerID))
	if err != nil {
		return nil, fmt.Errorf("list hotels of offer %d: %w", offerID, err)
	}
	hotels := make([]hotel.Hotel, 0, len(rows))
	for _, row := range rows {
		h, err := mapper.ToOfferHotelDomain(row)
		if err != nil {
			return nil, fmt.Errorf("map offer hotel %d: %w", row.ID, err)
		}
		hotels = append(hotels, h)
	}
	return hotels, nil
}

// Insert добавляет новую позицию.
func (r *OfferHotelRepository) Insert(ctx context.Context, h hotel.Hotel) error {
	if _, err := queriesFor(ctx, r.queries).InsertOfferHotel(ctx, mapper.ToInsertOfferHotelParams(h)); err != nil {
		return fmt.Errorf("insert hotel of offer %d: %w", h.OfferID, err)
	}
	return nil
}

// Update заменяет поля сохранённой позиции, включая её порядок.
func (r *OfferHotelRepository) Update(ctx context.Context, h hotel.Hotel) error {
	if err := queriesFor(ctx, r.queries).UpdateOfferHotel(ctx, mapper.ToUpdateOfferHotelParams(h)); err != nil {
		return fmt.Errorf("update offer hotel %d: %w", h.ID, err)
	}
	return nil
}

// Delete удаляет перечисленные позиции оффера.
func (r *OfferHotelRepository) Delete(ctx context.Context, offerID int, ids []int) error {
	err := queriesFor(ctx, r.queries).DeleteOfferHotels(ctx, db.DeleteOfferHotelsParams{
		OfferID: int32(offerID),
		IDs:     toInt32s(ids),
	})
	if err != nil {
		return fmt.Errorf("delete hotels of offer %d: %w", offerID, err)
	}
	return nil
}
