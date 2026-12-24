package offerhttp

import (
	"strings"

	"api/internal/application/offerhotel"
	"api/internal/presentation/http/httpx"
)

// HotelInput — позиция с собственными полями. Отель и категория задаются
// идентификаторами справочника или новыми записями в теле запроса.
type HotelInput struct {
	// ID сохраняет идентификатор позиции при PATCH. В POST поле отсутствует.
	ID                 *int                  `json:"id" example:"7"`
	HotelID            *int                  `json:"hotel_id" validate:"required_without=NewHotel,excluded_with=NewHotel" example:"12"`
	NewHotel           *NewHotelInput        `json:"new_hotel"`
	RoomCategoryID     *int                  `json:"room_category_id" validate:"required_without=NewRoomCategory,excluded_with=NewRoomCategory" example:"42"`
	NewRoomCategory    *NewRoomCategoryInput `json:"new_room_category"`
	Name               string                `json:"name" validate:"required,max=200" example:"Rixos Premium Belek"`
	Stars              *int                  `json:"stars" validate:"required,min=0,max=5" example:"5"`
	Address            string                `json:"address" validate:"max=500"`
	Description        string                `json:"description" validate:"max=5000"`
	PhotoURLs          []string              `json:"photo_urls" validate:"max=20,dive,max=2000"`
	RoomName           string                `json:"room_name" validate:"max=200" example:"Family Suite"`
	RoomDescription    string                `json:"room_description" validate:"max=2000"`
	RoomPhotoURLs      []string              `json:"room_photo_urls" validate:"max=20,dive,max=2000"`
	CheckIn            httpx.LocalDate       `json:"check_in" validate:"required" swaggertype:"string" format:"date" example:"2026-05-14"`
	CheckOut           httpx.LocalDate       `json:"check_out" validate:"required" swaggertype:"string" format:"date" example:"2026-05-17"`
	Price              string                `json:"price" validate:"required" example:"45000.00"`
	Currency           string                `json:"currency" validate:"required" example:"RUB"`
	ServiceFee         string                `json:"service_fee" validate:"required_with=ServiceFeeCurrency" example:"15.00"`
	ServiceFeeCurrency string                `json:"service_fee_currency" validate:"required_with=ServiceFee" example:"USD"`
	ManagerComment     string                `json:"manager_comment" validate:"max=2000"`
}

// NewHotelInput — запись справочника, которая создаётся вместе с оффером.
type NewHotelInput struct {
	Name        string   `json:"name" validate:"required,max=200"`
	Stars       *int     `json:"stars" validate:"required,min=0,max=5"`
	Address     string   `json:"address" validate:"max=500"`
	Description string   `json:"description" validate:"max=5000"`
	PhotoURLs   []string `json:"photo_urls" validate:"max=20,dive,max=2000"`
}

// NewRoomCategoryInput — новая категория выбранного или нового отеля.
type NewRoomCategoryInput struct {
	Name        string   `json:"name" validate:"required,max=200"`
	Description string   `json:"description" validate:"max=2000"`
	PhotoURLs   []string `json:"photo_urls" validate:"max=20,dive,max=2000"`
}

// NormalizeHotels обрезает пробелы по краям обязательных названий.
func NormalizeHotels(hotels []HotelInput) {
	for i := range hotels {
		h := &hotels[i]
		h.Name = strings.TrimSpace(h.Name)
		if h.NewHotel != nil {
			h.NewHotel.Name = strings.TrimSpace(h.NewHotel.Name)
		}
		if h.NewRoomCategory != nil {
			h.NewRoomCategory.Name = strings.TrimSpace(h.NewRoomCategory.Name)
		}
	}
}

// ToHotelInputs переводит проверенное тело запроса в команду.
func ToHotelInputs(hotels []HotelInput) []offerhotel.Input {
	out := make([]offerhotel.Input, 0, len(hotels))
	for _, h := range hotels {
		input := offerhotel.Input{
			ID: h.ID, HotelID: h.HotelID, RoomCategoryID: h.RoomCategoryID,
			Name: h.Name, Stars: *h.Stars, Address: h.Address, Description: h.Description, PhotoURLs: h.PhotoURLs,
			RoomName: h.RoomName, RoomDescription: h.RoomDescription, RoomPhotoURLs: h.RoomPhotoURLs,
			CheckIn: h.CheckIn.Time(), CheckOut: h.CheckOut.Time(),
			Price: h.Price, Currency: h.Currency, ServiceFee: h.ServiceFee, ServiceFeeCurrency: h.ServiceFeeCurrency,
			ManagerComment: h.ManagerComment,
		}
		if n := h.NewHotel; n != nil {
			input.NewHotel = &offerhotel.NewHotelInput{
				Name: n.Name, Stars: *n.Stars, Address: n.Address, Description: n.Description, PhotoURLs: n.PhotoURLs,
			}
		}
		if n := h.NewRoomCategory; n != nil {
			input.NewRoomCategory = &offerhotel.NewRoomCategoryInput{
				Name: n.Name, Description: n.Description, PhotoURLs: n.PhotoURLs,
			}
		}
		out = append(out, input)
	}
	return out
}
