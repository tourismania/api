// Package createoffer holds the CreateOffer command, its handler and
// result.
package createoffer

import (
	"api/internal/application/helpers"
	"api/internal/application/offerhotel"
	"api/internal/domain/offer"

	"github.com/google/uuid"
)

// FlightInput — DTO одного перелёта (цена, валюта, сегменты); общий для
// create_offer и update_offer, см. helpers.FlightInput.
type FlightInput = helpers.FlightInput

// FlightSegmentInput — DTO одного сегмента перелёта, см. helpers.FlightSegmentInput.
type FlightSegmentInput = helpers.FlightSegmentInput

// HotelInput — общая форма позиции для создания и изменения оффера.
type HotelInput = offerhotel.Input

// Command represents the intent to publish a new offer under the
// caller's own agency. The request body never carries agency_id: the
// caller is identified only by CurrentUserUUID (the immutable uuid
// carried in the JWT); the handler resolves agency_id and role from the
// DB itself, so they always reflect the latest state rather than a
// value trusted from presentation.
type Command struct {
	Title       string
	Description string
	Status      offer.Status
	// Flights — перелёты оффера в порядке сохранения. nil или пустой срез —
	// оффер создаётся без перелётов.
	Flights []FlightInput

	// Hotels — Отели для нового оффера в порядке запроса.
	Hotels []HotelInput

	CurrentUserUUID uuid.UUID
}
