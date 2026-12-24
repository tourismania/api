package offerhotel

import (
	"context"
	"time"

	"api/internal/domain/offer/hotel"
)

// Finder читает сохранённые позиции одного оффера.
type Finder interface {
	FindByOfferID(ctx context.Context, offerID int) ([]hotel.Hotel, error)
}

// Result — поля сохранённой позиции без данных справочника.
type Result struct {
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

// ToResults переводит позиции в значения для карточки.
func ToResults(hotels []hotel.Hotel) []Result {
	out := make([]Result, 0, len(hotels))
	for _, h := range hotels {
		var fee, feeCurrency *string
		if h.ServiceFee != nil {
			amount, currency := h.ServiceFee.String(), h.ServiceFee.Currency.Code
			fee, feeCurrency = &amount, &currency
		}
		out = append(out, Result{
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
