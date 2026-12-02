package helpers

import (
	"errors"
	"time"

	"api/internal/application/apperror"
	directory "api/internal/domain/hotel"
	"api/internal/domain/money"
	"api/internal/domain/offer/hotel"
)

// OfferHotelInput — данные позиции и ссылки или новые записи справочника.
type OfferHotelInput struct {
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

// BuildOfferHotels проверяет позиции и новые записи до открытия транзакции.
func BuildOfferHotels(inputs []OfferHotelInput) ([]hotel.Input, error) {
	out := make([]hotel.Input, 0, len(inputs))
	for _, in := range inputs {
		h, err := buildOfferHotel(in)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, nil
}

func buildOfferHotel(in OfferHotelInput) (hotel.Input, error) {
	if in.ID != nil && *in.ID <= 0 {
		return hotel.Input{}, hotel.ErrOfferHotelNotFound
	}
	price, err := money.Parse(in.Price, in.Currency)
	if err != nil {
		return hotel.Input{}, priceFieldError(err)
	}
	fee, err := serviceFee(in.ServiceFee, in.ServiceFeeCurrency)
	if err != nil {
		return hotel.Input{}, err
	}
	h, err := hotel.New(hotel.Hotel{
		Name: in.Name, Stars: in.Stars, Address: in.Address, Description: in.Description,
		RoomName: in.RoomName, RoomDescription: in.RoomDescription, ManagerComment: in.ManagerComment,
		CheckIn: in.CheckIn, CheckOut: in.CheckOut, Price: price, ServiceFee: fee,
		PhotoURLs: in.PhotoURLs, RoomPhotoURLs: in.RoomPhotoURLs,
	})
	if err != nil {
		var fieldErr *hotel.FieldError
		if errors.As(err, &fieldErr) {
			err = apperror.NewFieldError(fieldErr.Field, fieldErr.Rule, err)
		}
		return hotel.Input{}, err
	}
	if in.ID != nil {
		h.ID = *in.ID
	}
	if in.HotelID != nil {
		h.HotelID = *in.HotelID
	}
	if in.RoomCategoryID != nil {
		h.RoomCategoryID = *in.RoomCategoryID
	}

	result := hotel.Input{Hotel: h}
	if n := in.NewHotel; n != nil {
		value, err := directory.New(0, n.Name, n.Stars, n.Address, n.Description, n.PhotoURLs)
		if err != nil {
			return hotel.Input{}, directoryFieldError(err)
		}
		result.NewHotel = &value
	}
	if n := in.NewRoomCategory; n != nil {
		value, err := directory.NewRoomCategory(0, n.Name, n.Description, n.PhotoURLs)
		if err != nil {
			return hotel.Input{}, directoryFieldError(err)
		}
		result.NewRoomCategory = &value
	}
	return result, nil
}

func serviceFee(amount, currency string) (*money.Money, error) {
	switch {
	case amount == "" && currency == "":
		return nil, nil
	case amount == "":
		return nil, apperror.NewFieldError("ServiceFee", "required_with", money.ErrAmountInvalid)
	case currency == "":
		return nil, apperror.NewFieldError("ServiceFeeCurrency", "required_with", money.ErrCurrencyUnsupported)
	}
	fee, err := money.Parse(amount, currency)
	switch {
	case errors.Is(err, money.ErrCurrencyUnsupported):
		return nil, apperror.NewFieldError("ServiceFeeCurrency", currencyRule, err)
	case err != nil:
		return nil, apperror.NewFieldError("ServiceFee", priceRule, err)
	default:
		return &fee, nil
	}
}

func directoryFieldError(err error) error {
	switch {
	case errors.Is(err, directory.ErrNameInvalid), errors.Is(err, directory.ErrRoomCategoryNameInvalid):
		return apperror.NewFieldError("Name", "text", err)
	case errors.Is(err, directory.ErrStarsInvalid):
		return apperror.NewFieldError("Stars", "range", err)
	case errors.Is(err, directory.ErrAddressInvalid):
		return apperror.NewFieldError("Address", "text", err)
	case errors.Is(err, directory.ErrDescriptionInvalid), errors.Is(err, directory.ErrRoomCategoryDescriptionInvalid):
		return apperror.NewFieldError("Description", "text", err)
	case errors.Is(err, directory.ErrPhotoURLsInvalid):
		return apperror.NewFieldError("PhotoURLs", "url", err)
	default:
		return err
	}
}
