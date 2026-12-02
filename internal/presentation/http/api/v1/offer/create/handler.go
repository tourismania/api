package createofferhttp

import (
	offerhttp "api/internal/presentation/http/api/v1/offer"
	"errors"
	"net/http"

	"api/internal/application/apperror"
	createoffer "api/internal/application/command/create_offer"
	"api/internal/domain/offer"
	"api/internal/presentation/http/httpx"
	custommw "api/internal/presentation/http/middleware"

	"github.com/go-playground/validator/v10"
)

// Handler turns HTTP requests into CreateOffer commands.
type Handler struct {
	useCase  createoffer.UseCase
	validate *validator.Validate
}

// NewHandler constructs the handler.
func NewHandler(uc createoffer.UseCase, v *validator.Validate) *Handler {
	return &Handler{useCase: uc, validate: v}
}

// Handle is the http.HandlerFunc.
//
//	@Summary      Create an offer
//	@Description  Publishes a new offer under the caller's own agency. Requires ROLE_AGENT or ROLE_SUPER_ADMIN. Optional "flights" key attaches one or more flights (each an ordered list of nonstop segments) atomically with offer creation.
//	@Tags         Offers
//	@Accept       json
//	@Produce      json
//	@Param        body  body      CreateOfferRequest  true  "Offer payload"
//	@Success      201   {object}  CreateOfferResponse
//	@Failure      400   {object}  httpx.ErrorBody
//	@Failure      401   {object}  httpx.ErrorBody
//	@Failure      403   {object}  httpx.ErrorBody
//	@Failure      500   {object}  httpx.ErrorBody
//	@Security     Bearer
//	@Router       /api/v1/offers [post]
func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	var req CreateOfferRequest
	if err := httpx.DecodeJSON(r, &req, h.validate); err != nil {
		if errors.Is(err, httpx.ErrBadJSON) {
			httpx.WriteDecodeError(w, err)
			return
		}
		httpx.WriteValidationError(w, err)
		return
	}

	currentUserUUID, ok := custommw.CurrentUserUUIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	res, err := h.useCase.Handle(r.Context(), createoffer.Command{
		Title:           req.Title,
		Description:     req.Description,
		Status:          offer.Status(req.Status),
		Flights:         toFlightInputs(req.Flights),
		Hotels:          offerhttp.ToHotelInputs(req.Hotels),
		CurrentUserUUID: currentUserUUID,
	})
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrUnauthenticated):
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated")
		case errors.Is(err, apperror.ErrForbidden):
			httpx.WriteError(w, http.StatusForbidden, "insufficient role")
		case isFieldError(err):
			fe, _ := apperror.AsFieldError(err)
			httpx.WriteFieldValidationError(w, fe.Field, fe.Rule)
		case errors.Is(err, apperror.ErrValidation):
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, CreateOfferResponse{ID: res.ID, UUID: res.UUID})
}

// toFlightInputs конвертирует presentation-DTO запроса в
// Application-DTO (createoffer.FlightInput) — чисто структурный reshape.
// Presentation-слой ничего не знает про domain/offer — разбор цены,
// сборку доменных flight.Segment/flight.Flight и их валидацию делает уже
// createoffer.Handler.
func toFlightInputs(in []FlightInput) []createoffer.FlightInput {
	if len(in) == 0 {
		return nil
	}
	flights := make([]createoffer.FlightInput, 0, len(in))
	for _, f := range in {
		segs := make([]createoffer.FlightSegmentInput, 0, len(f.Segments))
		for _, s := range f.Segments {
			segs = append(segs, createoffer.FlightSegmentInput{
				DepartureAirportICAO: s.DepartureAirportICAO,
				ArrivalAirportICAO:   s.ArrivalAirportICAO,
				DepartureAt:          s.DepartureAt.Time(),
				ArrivalAt:            s.ArrivalAt.Time(),
				CabinClass:           string(s.CabinClass),
				AirlineID:            s.AirlineID,
				FlightNumber:         s.FlightNumber,
			})
		}
		flights = append(flights, createoffer.FlightInput{
			Price:          f.Price,
			Currency:       f.Currency,
			ManagerComment: f.ManagerComment,
			Segments:       segs,
		})
	}
	return flights
}

// isFieldError — ошибка валидации конкретного поля, её отдаём с meta.
func isFieldError(err error) bool {
	_, ok := apperror.AsFieldError(err)
	return ok
}
