package helpers

import (
	"context"
	"time"

	"api/internal/domain/offer/hotel"
)

// HotelFinder читает сохранённые позиции одного оффера.
type HotelFinder interface {
	FindByOfferID(ctx context.Context, offerID int) ([]hotel.Hotel, error)
}

// HotelResult — поля сохранённой позиции без данных справочника.
type HotelResult struct {
	ID                 int
	HotelID            int
	RoomCategoryID     int
	Name               string
	Stars              int
	Address            string
	Description        string
	PhotoURLs          []string
	RoomName           string
	RoomDescription    string
	RoomPhotoURLs      []string
	CheckIn            time.Time
	CheckOut           time.Time
	Price              string
	Currency           string
	ServiceFee         *string
	ServiceFeeCurrency *string
	ManagerComment     string
}

// ToHotelResults переводит позиции в значения для карточки.
func ToHotelResults(hotels []hotel.Hotel) []HotelResult {
	out := make([]HotelResult, 0, len(hotels))
	for _, h := range hotels {
		var fee, feeCurrency *string
		if h.ServiceFee != nil {
			amount, currency := h.ServiceFee.String(), h.ServiceFee.Currency.Code
			fee, feeCurrency = &amount, &currency
		}
		out = append(out, HotelResult{
			ID:                 h.ID,
			HotelID:            h.HotelID,
			RoomCategoryID:     h.RoomCategoryID,
			Name:               h.Name,
			Stars:              h.Stars,
			Address:            h.Address,
			Description:        h.Description,
			PhotoURLs:          append([]string{}, h.PhotoURLs...),
			RoomName:           h.RoomName,
			RoomDescription:    h.RoomDescription,
			RoomPhotoURLs:      append([]string{}, h.RoomPhotoURLs...),
			CheckIn:            h.CheckIn,
			CheckOut:           h.CheckOut,
			Price:              h.Price.String(),
			Currency:           h.Price.Currency.Code,
			ServiceFee:         fee,
			ServiceFeeCurrency: feeCurrency,
			ManagerComment:     h.ManagerComment,
		})
	}
	return out
}
