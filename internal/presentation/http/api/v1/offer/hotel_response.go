package offerhttp

import "api/internal/application/helpers"

// HotelResponse — собственные поля позиции, включая ссылки на справочник.
type HotelResponse struct {
	ID                 int       `json:"id"`
	HotelID            int       `json:"hotel_id"`
	RoomCategoryID     int       `json:"room_category_id"`
	Name               string    `json:"name"`
	Stars              int       `json:"stars"`
	Address            string    `json:"address"`
	Description        string    `json:"description"`
	PhotoURLs          []string  `json:"photo_urls"`
	RoomName           string    `json:"room_name"`
	RoomDescription    string    `json:"room_description"`
	RoomPhotoURLs      []string  `json:"room_photo_urls"`
	CheckIn            LocalDate `json:"check_in" swaggertype:"string" format:"date" example:"2026-05-14"`
	CheckOut           LocalDate `json:"check_out" swaggertype:"string" format:"date" example:"2026-05-14"`
	Price              string    `json:"price"`
	Currency           string    `json:"currency"`
	ServiceFee         *string   `json:"service_fee"`
	ServiceFeeCurrency *string   `json:"service_fee_currency"`
	ManagerComment     string    `json:"manager_comment"`
}

// ToHotelResponses оформляет позиции для ответа карточки.
func ToHotelResponses(hotels []helpers.HotelResult) []HotelResponse {
	out := make([]HotelResponse, 0, len(hotels))
	for _, h := range hotels {
		out = append(out, HotelResponse{
			ID:                 h.ID,
			HotelID:            h.HotelID,
			RoomCategoryID:     h.RoomCategoryID,
			Name:               h.Name,
			Stars:              h.Stars,
			Address:            h.Address,
			Description:        h.Description,
			PhotoURLs:          h.PhotoURLs,
			RoomName:           h.RoomName,
			RoomDescription:    h.RoomDescription,
			RoomPhotoURLs:      h.RoomPhotoURLs,
			CheckIn:            LocalDate{date: h.CheckIn},
			CheckOut:           LocalDate{date: h.CheckOut},
			Price:              h.Price,
			Currency:           h.Currency,
			ServiceFee:         h.ServiceFee,
			ServiceFeeCurrency: h.ServiceFeeCurrency,
			ManagerComment:     h.ManagerComment,
		})
	}
	return out
}
