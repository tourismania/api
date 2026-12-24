// Package offerhotel описывает общие данные позиций проживания на границе
// команд записи и запросов карточки оффера.
package offerhotel

import "time"

// Input — данные позиции и ссылки или новые записи справочника.
type Input struct {
	ID, HotelID, RoomCategoryID    *int
	NewHotel                       *NewHotelInput
	NewRoomCategory                *NewRoomCategoryInput
	Name                           string
	Stars                          int
	Address, Description           string
	RoomName, RoomDescription      string
	ManagerComment                 string
	CheckIn, CheckOut              time.Time
	Price, Currency                string
	ServiceFee, ServiceFeeCurrency string
	PhotoURLs, RoomPhotoURLs       []string
}

// NewHotelInput — поля новой записи справочника.
type NewHotelInput struct {
	Name, Address, Description string
	Stars                      int
	PhotoURLs                  []string
}

// NewRoomCategoryInput — поля новой категории номера.
type NewRoomCategoryInput struct {
	Name, Description string
	PhotoURLs         []string
}
