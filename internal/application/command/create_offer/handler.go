package createoffer

import (
	"api/internal/application/helpers"
	"context"

	"api/internal/application/apperror"
	"api/internal/application/txmanager"
	"api/internal/domain/offer"
	"api/internal/domain/offer/flight"
	"api/internal/domain/offer/hotel"
	"api/internal/domain/user"
)

// UseCase is the port the presentation layer depends on.
type UseCase interface {
	Handle(ctx context.Context, cmd Command) (Result, error)
}

// Handler executes the CreateOffer command by delegating to the domain
// offer.Manager service. Keeping the handler thin preserves DDD: business
// invariants and ownership rules stay in the domain layer. Resolving
// the acting principal (agency_id, roles) from its uuid is delegated to
// the domain user.Finder, not to presentation-layer middleware,
// so it always reflects the latest DB state. Every domain error is
// translated to apperror before it leaves this handler — presentation
// never sees a domain sentinel directly. Creating the offer and
// (if any) its flights is wrapped in a single txManager.WithinTx so an
// offer is never left without the flights it was created with.
//
// offerManager/offerFlightManager/userFinder — конкретные доменные
// сервисы (*service.X), а не интерфейсы: они не подменяются другой
// реализацией, поэтому абстракция не нужна (единый паттерн для всех
// Command/Query Handler'ов в проекте). txManager — наоборот, интерфейс
// application/txmanager.TxManager: это порт с двумя реализациями
// (реальный Postgres-менеджер в infrastructure и no-op в юнит-тестах),
// поэтому ему, в отличие от доменных сервисов, необходима абстракция.
type Handler struct {
	offerManager       *offer.Manager
	offerFlightManager *flight.Manager
	offerHotelManager  *hotel.Manager
	userFinder         *user.Finder
	txManager          txmanager.TxManager
}

// NewHandler constructs the handler.
func NewHandler(offerManager *offer.Manager, offerFlightManager *flight.Manager, offerHotelManager *hotel.Manager, userFinder *user.Finder, txManager txmanager.TxManager) *Handler {
	return &Handler{
		offerManager:       offerManager,
		offerFlightManager: offerFlightManager,
		offerHotelManager:  offerHotelManager,
		userFinder:         userFinder,
		txManager:          txManager,
	}
}

// Handle satisfies UseCase.
func (h *Handler) Handle(ctx context.Context, cmd Command) (Result, error) {
	actor, err := h.userFinder.Resolve(ctx, cmd.CurrentUserUUID)
	if err != nil {
		return Result{}, apperror.FromDomainError(err)
	}

	flights, err := helpers.BuildFlights(cmd.Flights)
	if err != nil {
		return Result{}, apperror.FromDomainError(err)
	}

	hotels, err := helpers.BuildOfferHotels(cmd.Hotels)
	if err != nil {
		return Result{}, apperror.FromDomainError(err)
	}

	var result Result
	err = h.txManager.WithinTx(ctx, func(txCtx context.Context) error {
		offer, err := h.offerManager.Insert(txCtx, cmd.Title, cmd.Description, cmd.Status, actor)
		if err != nil {
			return err
		}
		if len(flights) > 0 {
			if err := h.offerFlightManager.ReplaceForOffer(txCtx, offer.ID, flights); err != nil {
				return err
			}
		}
		if len(hotels) > 0 {
			if err := h.offerHotelManager.SaveForOffer(txCtx, offer.ID, offer.AgencyID, hotels); err != nil {
				return err
			}
		}
		result = Result{ID: offer.ID, UUID: offer.UUID}
		return nil
	})
	if err != nil {
		return Result{}, apperror.FromDomainError(err)
	}
	return result, nil
}
