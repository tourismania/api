package apperror

import (
	"api/internal/domain/agency"
	"api/internal/domain/hotel"
	"api/internal/domain/money"
	"api/internal/domain/offer"
	"api/internal/domain/offer/flight"
	offerhotel "api/internal/domain/offer/hotel"
	"api/internal/domain/user"
	"errors"
	"fmt"
)

// FromDomainError translates a domain sentinel error into one of the
// apperror outcomes above, preserving the original message text so
// clients still see a specific reason. Unrecognized errors are returned
// unchanged — the caller's default case treats them as unexpected
// (500), which is the correct behaviour for a bug rather than a
// business rule violation.
func FromDomainError(err error) error {
	switch {
	case err == nil:
		return nil
	case isFieldError(err):
		// Уже ошибка валидации с полем — переупаковка потеряла бы поле.
		return err
	case errors.Is(err, user.ErrActorNotFound):
		return fmt.Errorf("%w: %s", ErrUnauthenticated, err.Error())
	case errors.Is(err, offer.ErrInsufficientRole):
		return fmt.Errorf("%w: %s", ErrForbidden, err.Error())
	case errors.Is(err, offer.ErrNotFound),
		errors.Is(err, hotel.ErrNotFound):
		return fmt.Errorf("%w: %s", ErrNotFound, err.Error())
	case errors.Is(err, offer.ErrTitleInvalid),
		errors.Is(err, offer.ErrStatusInvalid),
		errors.Is(err, agency.ErrNotFound),
		errors.Is(err, agency.ErrInactive),
		errors.Is(err, flight.ErrAirportNotFound),
		errors.Is(err, flight.ErrSegmentsEmpty),
		errors.Is(err, flight.ErrSegmentChronologyInvalid),
		errors.Is(err, flight.ErrSegmentDiscontinuous),
		errors.Is(err, flight.ErrLayoverNonPositive),
		errors.Is(err, flight.ErrManagerCommentInvalid),
		errors.Is(err, flight.ErrCabinClassInvalid),
		errors.Is(err, flight.ErrAirlineRequired),
		errors.Is(err, flight.ErrAirlineNotFound),
		errors.Is(err, hotel.ErrRoomCategoryNameTaken),
		errors.Is(err, offerhotel.ErrCheckOutNotAfterCheckIn),
		errors.Is(err, offerhotel.ErrHotelNotFound),
		errors.Is(err, offerhotel.ErrRoomCategoryNotFound),
		errors.Is(err, offerhotel.ErrOfferHotelNotFound),
		errors.Is(err, offerhotel.ErrDuplicateOfferHotelID),
		errors.Is(err, money.ErrCurrencyUnsupported),
		errors.Is(err, money.ErrAmountInvalid):
		return fmt.Errorf("%w: %s", ErrValidation, err.Error())
	default:
		return err
	}
}

// isFieldError — в цепочке уже есть *FieldError.
func isFieldError(err error) bool {
	_, ok := AsFieldError(err)
	return ok
}
