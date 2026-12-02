// Package hotel описывает отели в составе оффера.
package hotel

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"api/internal/domain/content"
	directory "api/internal/domain/hotel"
	"api/internal/domain/money"
)

const managerCommentMaxLength = 2000

var (
	// ErrCheckOutNotAfterCheckIn — выезд не позже заезда.
	ErrCheckOutNotAfterCheckIn = errors.New("hotel check-out must be strictly after check-in")
	// ErrHotelNotFound — ссылка на недоступный отель справочника.
	ErrHotelNotFound = errors.New("offer hotel references an unknown hotel")
	// ErrRoomCategoryNotFound — ссылка на недоступную категорию выбранного отеля.
	ErrRoomCategoryNotFound = errors.New("offer hotel references an unknown room category")
	// ErrOfferHotelNotFound — позиция отсутствует в данном оффере.
	ErrOfferHotelNotFound = errors.New("offer hotel not found")
	// ErrDuplicateOfferHotelID — позиция указана в наборе повторно.
	ErrDuplicateOfferHotelID = errors.New("duplicate offer hotel id")
)

// Hotel — собственные данные позиции оффера и ссылки на справочник агентства.
type Hotel struct {
	ID, OfferID, Position                     int
	HotelID, RoomCategoryID                   int
	Name                                      string
	Stars                                     int
	Address, Description                      string
	RoomName, RoomDescription, ManagerComment string
	CheckIn, CheckOut                         time.Time
	Price                                     money.Money
	ServiceFee                                *money.Money
	PhotoURLs, RoomPhotoURLs                  []string
}

// FieldError — нарушение правила содержательного поля позиции.
type FieldError struct {
	Field string
	Rule  string
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Rule)
}

// New проверяет собственные поля позиции и копирует её списки фото.
func New(h Hotel) (Hotel, error) {
	h.Name = strings.TrimSpace(h.Name)
	if h.Name == "" {
		return Hotel{}, &FieldError{Field: "Name", Rule: "required"}
	}
	if h.Stars < directory.MinStars {
		return Hotel{}, &FieldError{Field: "Stars", Rule: "min"}
	}
	if h.Stars > directory.MaxStars {
		return Hotel{}, &FieldError{Field: "Stars", Rule: "max"}
	}

	for _, field := range []struct {
		name, value string
		maxLen      int
	}{
		{"Name", h.Name, directory.NameMaxLength},
		{"Address", h.Address, directory.AddressMaxLength},
		{"Description", h.Description, directory.DescriptionMaxLength},
		{"RoomName", h.RoomName, directory.NameMaxLength},
		{"RoomDescription", h.RoomDescription, directory.RoomCategoryDescriptionMaxLength},
		{"ManagerComment", h.ManagerComment, managerCommentMaxLength},
	} {
		if utf8.RuneCountInString(field.value) > field.maxLen {
			return Hotel{}, &FieldError{Field: field.name, Rule: "max"}
		}
		if err := content.CheckText(field.value); err != nil {
			return Hotel{}, &FieldError{Field: field.name, Rule: "text"}
		}
	}
	if err := checkPhotoURLs("PhotoURLs", h.PhotoURLs); err != nil {
		return Hotel{}, err
	}
	if err := checkPhotoURLs("RoomPhotoURLs", h.RoomPhotoURLs); err != nil {
		return Hotel{}, err
	}

	h.CheckIn = localDate(h.CheckIn)
	h.CheckOut = localDate(h.CheckOut)
	if !h.CheckOut.After(h.CheckIn) {
		return Hotel{}, ErrCheckOutNotAfterCheckIn
	}
	h.PhotoURLs = append([]string{}, h.PhotoURLs...)
	h.RoomPhotoURLs = append([]string{}, h.RoomPhotoURLs...)
	if h.ServiceFee != nil {
		fee := *h.ServiceFee
		h.ServiceFee = &fee
	}
	return h, nil
}

func checkPhotoURLs(field string, urls []string) error {
	if len(urls) > directory.PhotoURLsMaxCount {
		return &FieldError{Field: field, Rule: "max"}
	}
	for i, raw := range urls {
		if utf8.RuneCountInString(raw) > directory.PhotoURLMaxLength {
			return &FieldError{Field: fmt.Sprintf("%s[%d]", field, i), Rule: "max"}
		}
		if err := content.CheckPhotoURL(raw); err != nil {
			return &FieldError{Field: fmt.Sprintf("%s[%d]", field, i), Rule: "url"}
		}
	}
	return nil
}

func localDate(date time.Time) time.Time {
	y, m, d := date.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
