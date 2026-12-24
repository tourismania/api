package mapper

import (
	"errors"
	"fmt"

	"api/internal/domain/money"
	"api/internal/domain/offer/hotel"
	"api/internal/infrastructure/persistence/postgres/db"
)

// ToOfferHotelDomain собирает позицию из её собственной строки хранения.
func ToOfferHotelDomain(row db.ListOfferHotelsByOfferIDRow) (hotel.Hotel, error) {
	price, err := money.FromMinor(row.PriceMinor, row.Currency)
	if err != nil {
		return hotel.Hotel{}, fmt.Errorf("decode offer hotel price: %w", err)
	}
	var fee *money.Money
	if (row.ServiceFeeMinor == nil) != (row.ServiceFeeCurrency == nil) {
		return hotel.Hotel{}, errors.New("incomplete offer hotel service fee")
	}
	if row.ServiceFeeMinor != nil {
		value, err := money.FromMinor(*row.ServiceFeeMinor, *row.ServiceFeeCurrency)
		if err != nil {
			return hotel.Hotel{}, fmt.Errorf("decode offer hotel service fee: %w", err)
		}
		fee = &value
	}
	return hotel.Hotel{
		ID:              int(row.ID),
		OfferID:         int(row.OfferID),
		Position:        int(row.Position),
		HotelID:         int(row.HotelID),
		RoomCategoryID:  int(row.RoomCategoryID),
		Name:            row.Name,
		Stars:           int(row.Stars),
		Address:         row.Address,
		Description:     row.Description,
		RoomName:        row.RoomName,
		RoomDescription: row.RoomDescription,
		ManagerComment:  row.ManagerComment,
		CheckIn:         row.CheckIn,
		CheckOut:        row.CheckOut,
		PhotoURLs:       nonNilStrings(row.PhotoURLs),
		RoomPhotoURLs:   nonNilStrings(row.RoomPhotoURLs),
		Price:           price,
		ServiceFee:      fee,
	}, nil
}

// ToInsertOfferHotelParams переводит поля позиции в столбцы БД.
func ToInsertOfferHotelParams(h hotel.Hotel) db.InsertOfferHotelParams {
	var feeMinor *int64
	var feeCurrency *string
	if h.ServiceFee != nil {
		feeMinor = &h.ServiceFee.AmountMinor
		feeCurrency = &h.ServiceFee.Currency.Code
	}
	return db.InsertOfferHotelParams{
		OfferID:            int32(h.OfferID),
		Position:           int32(h.Position),
		HotelID:            int32(h.HotelID),
		RoomCategoryID:     int32(h.RoomCategoryID),
		Name:               h.Name,
		Stars:              int16(h.Stars),
		Address:            h.Address,
		Description:        h.Description,
		RoomName:           h.RoomName,
		RoomDescription:    h.RoomDescription,
		ManagerComment:     h.ManagerComment,
		CheckIn:            h.CheckIn,
		CheckOut:           h.CheckOut,
		PhotoURLs:          nonNilStrings(h.PhotoURLs),
		RoomPhotoURLs:      nonNilStrings(h.RoomPhotoURLs),
		PriceMinor:         h.Price.AmountMinor,
		Currency:           h.Price.Currency.Code,
		ServiceFeeMinor:    feeMinor,
		ServiceFeeCurrency: feeCurrency,
	}
}

// ToUpdateOfferHotelParams включает id при записи той же позиции.
func ToUpdateOfferHotelParams(h hotel.Hotel) db.UpdateOfferHotelParams {
	insert := ToInsertOfferHotelParams(h)
	return db.UpdateOfferHotelParams{
		ID:                 int32(h.ID),
		OfferID:            insert.OfferID,
		Position:           insert.Position,
		HotelID:            insert.HotelID,
		RoomCategoryID:     insert.RoomCategoryID,
		Name:               insert.Name,
		Stars:              insert.Stars,
		Address:            insert.Address,
		Description:        insert.Description,
		RoomName:           insert.RoomName,
		RoomDescription:    insert.RoomDescription,
		ManagerComment:     insert.ManagerComment,
		CheckIn:            insert.CheckIn,
		CheckOut:           insert.CheckOut,
		PhotoURLs:          insert.PhotoURLs,
		RoomPhotoURLs:      insert.RoomPhotoURLs,
		PriceMinor:         insert.PriceMinor,
		Currency:           insert.Currency,
		ServiceFeeMinor:    insert.ServiceFeeMinor,
		ServiceFeeCurrency: insert.ServiceFeeCurrency,
	}
}
