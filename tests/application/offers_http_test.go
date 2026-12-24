package application_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	createoffer "api/internal/application/command/create_offer"
	updateoffer "api/internal/application/command/update_offer"
	getoffer "api/internal/application/query/get_offer"
	getpublishedoffer "api/internal/application/query/get_published_offer"
	listoffers "api/internal/application/query/list_offers"
	"api/internal/domain/agency"
	"api/internal/domain/airline"
	"api/internal/domain/airport"
	"api/internal/domain/offer"
	"api/internal/domain/offer/flight"
	"api/internal/domain/user"
	"api/internal/infrastructure/auth"
	createofferhttp "api/internal/presentation/http/api/v1/offer/create"
	getofferhttp "api/internal/presentation/http/api/v1/offer/get"
	getpublishedofferhttp "api/internal/presentation/http/api/v1/offer/get_published"
	listoffershttp "api/internal/presentation/http/api/v1/offer/list"
	updateofferhttp "api/internal/presentation/http/api/v1/offer/update"
	custommw "api/internal/presentation/http/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestJWTService generates a throwaway RSA keypair and returns a fully
// working auth.Service, so these tests exercise the real Issue/Verify
// path without touching config/jwt/*.pem (which are gitignored, real
// deployment keys).
func newTestJWTService(t *testing.T) *auth.Service {
	t.Helper()
	dir := t.TempDir()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privPath := filepath.Join(dir, "private.pem")
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	require.NoError(t, os.WriteFile(privPath, privPEM, 0o600))

	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	pubPath := filepath.Join(dir, "public.pem")
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})
	require.NoError(t, os.WriteFile(pubPath, pubPEM, 0o600))

	svc, err := auth.NewService(privPath, pubPath, "", time.Hour)
	require.NoError(t, err)
	return svc
}

// stubUserFinder implements the domain user.Repository port for
// tests — role and agency_id are resolved by domain/user.Finder,
// not by any presentation-layer middleware, so these HTTP tests wire the
// real application handlers and drive the whole resolve → authorize
// flow. Store is a no-op: these tests only exercise the read path.
type stubUserFinder struct {
	record *user.Record
}

func (s stubUserFinder) FindByUuid(_ context.Context, _ uuid.UUID) (*user.Record, error) {
	return s.record, nil
}

func (s stubUserFinder) Store(_ context.Context, _ user.User, _ string) (*int, error) {
	return nil, nil
}

// stubOfferRepo is a minimal offer.Repository test double. Its
// List method also satisfies listoffers.OfferLister (identical
// signature), so the same instance backs both the domain offer.Manager
// (write side) and the list query in these full-stack tests.
type stubOfferRepo struct {
	storeID int
	// storeCalled — Store вызывался (оффер создан).
	storeCalled bool
	// updateCalled — Update вызывался (базовые поля оффера записаны).
	updateCalled bool
	gotFilter    offer.Filter
	// found — оффер, который возвращает FindByUUID (nil — «не найден»).
	found *offer.Offer
	// listed — офферы, которые возвращает List.
	listed []offer.Offer
}

func (s *stubOfferRepo) Store(_ context.Context, _ offer.Offer) (int, error) {
	s.storeCalled = true
	return s.storeID, nil
}

func (s *stubOfferRepo) FindByUUID(_ context.Context, _ uuid.UUID) (*offer.Offer, error) {
	return s.found, nil
}

func (s *stubOfferRepo) List(_ context.Context, f offer.Filter) (offer.ListResult, error) {
	s.gotFilter = f
	return offer.ListResult{Offers: s.listed, TotalCount: int64(len(s.listed))}, nil
}

func (s *stubOfferRepo) Update(_ context.Context, _ offer.Offer) error {
	s.updateCalled = true
	return nil
}

func (s *stubOfferRepo) SoftDelete(_ context.Context, _ uuid.UUID) error { return nil }

// stubAgencyRepo is a minimal agency.Repository test double —
// every agency looked up is reported active.
type stubAgencyRepo struct{}

func (s stubAgencyRepo) Store(_ context.Context, _ agency.Agency) (int, error) { return 0, nil }

func (s stubAgencyRepo) FindByID(_ context.Context, id int) (*agency.Agency, error) {
	return &agency.Agency{ID: id, Status: agency.StatusActive}, nil
}

func (s stubAgencyRepo) SetStatus(_ context.Context, _ int, _ agency.Status) error { return nil }

func (s stubAgencyRepo) Exists(_ context.Context, _ int) (bool, error) { return true, nil }

// stubOfferFlightRepo is a minimal in-memory flight.Repository test
// double. Most of these HTTP tests never send a "flights" key, so it is
// usually just wired to satisfy the handler constructors; the flights
// tests assert on the recorded calls. Сохранённые перелёты держатся в
// stored (ID назначаются по порядку), поэтому после POST/PATCH их можно
// прочитать через GET.
type stubOfferFlightRepo struct {
	replaceCalled   bool
	replacedOfferID int
	replacedFlights []flight.Flight

	updateDetailsCalled bool

	stored []flight.Flight
	nextID int
}

func (s *stubOfferFlightRepo) FindByOfferID(_ context.Context, _ int) ([]flight.Flight, error) {
	return slices.Clone(s.stored), nil
}

func (s *stubOfferFlightRepo) ReplaceForOffer(_ context.Context, offerID int, flights []flight.Flight) error {
	s.replaceCalled = true
	s.replacedOfferID = offerID
	s.replacedFlights = flights
	s.stored = nil
	for _, f := range flights {
		s.nextID++
		f.ID = s.nextID
		f.OfferID = offerID
		s.stored = append(s.stored, f)
	}
	return nil
}

func (s *stubOfferFlightRepo) UpdateDetails(_ context.Context, _ int, updates []flight.DetailsUpdate) error {
	s.updateDetailsCalled = true
	for _, u := range updates {
		for i := range s.stored {
			if s.stored[i].ID == u.FlightID {
				s.stored[i].Price = u.Price
				s.stored[i].ManagerComment = u.ManagerComment
				// Сегменты копируются: срез разделяет массив с replacedFlights.
				segs := slices.Clone(s.stored[i].Segments)
				for j, d := range u.Segments {
					segs[j].CabinClass = d.CabinClass
					segs[j].AirlineID = d.AirlineID
					segs[j].FlightNumber = d.FlightNumber
				}
				s.stored[i].Segments = segs
			}
		}
	}
	return nil
}

// stubAirportRepo is a minimal airport.Repository test double. Без настройки
// (airports == nil) существует каждый код, без данных справочника; с airports —
// только записи из неё.
type stubAirportRepo struct {
	airports map[string]airport.Airport
}

func (stubAirportRepo) Search(_ context.Context, _ airport.Filter) (airport.SearchResult, error) {
	return airport.SearchResult{}, nil
}

func (stubAirportRepo) Upsert(_ context.Context, _ string, _ *string, _ string, _, _ float64, _ *int, _ int) error {
	return nil
}

// FindByICAOs reports every requested icao as existing — these HTTP
// tests care about the request/response contract, not airport
// reference-data validation (covered at the domain/integration level).
func (s stubAirportRepo) FindByICAOs(_ context.Context, icaos []string) ([]airport.Airport, error) {
	airports := make([]airport.Airport, 0, len(icaos))
	for _, icao := range icaos {
		if s.airports == nil {
			airports = append(airports, airport.Airport{ICAO: icao})
			continue
		}
		if a, ok := s.airports[icao]; ok {
			airports = append(airports, a)
		}
	}
	return airports, nil
}

// stubAirlineRepo — airline.Repository для HTTP-тестов. Без настройки
// (airlines == nil) существует каждый id ≥ 1: 1 — служебная «Неизвестная»,
// остальные — «Airline <id>»; с airlines — только записи из неё. Запросы
// FindByIDs считаются.
type stubAirlineRepo struct {
	airlines  map[int]airline.Airline
	findCalls int
}

func (s *stubAirlineRepo) Search(_ context.Context, _ airline.Filter) (airline.SearchResult, error) {
	return airline.SearchResult{}, nil
}

func (s *stubAirlineRepo) FindByIDs(_ context.Context, ids []int) ([]airline.Airline, error) {
	s.findCalls++
	out := make([]airline.Airline, 0, len(ids))
	for _, id := range ids {
		if s.airlines != nil {
			if a, ok := s.airlines[id]; ok {
				out = append(out, a)
			}
			continue
		}
		switch {
		case id == airline.UnknownID:
			out = append(out, airline.Airline{ID: id, Name: "Unknown", NameRU: "Неизвестная"})
		case id > airline.UnknownID:
			out = append(out, airline.Airline{ID: id, Name: fmt.Sprintf("Airline %d", id)})
		}
	}
	return out, nil
}

func (s *stubAirlineRepo) Insert(_ context.Context, _ string, _ airline.Airline) (int, error) {
	return 0, nil
}

func (s *stubAirlineRepo) Update(_ context.Context, _ int, _ airline.Airline) error { return nil }

func (s *stubAirlineRepo) ListSourceIDs(_ context.Context) (map[string][]airline.SourceRecord, error) {
	return nil, nil
}

func (s *stubAirlineRepo) MarkMerged(_ context.Context, _, _ int) error { return nil }

func (s *stubAirlineRepo) MarkMissing(_ context.Context, _ []int, _ time.Time) error { return nil }

func (s *stubAirlineRepo) ClearMissing(_ context.Context, _ []int) error { return nil }

// noopTxManager is a hand-written test double for txmanager.TxManager
// that runs fn directly against the given context.
type noopTxManager struct{}

func (noopTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// stubGetPublishedOfferUseCase implements getpublishedoffer.UseCase.
type stubGetPublishedOfferUseCase struct {
	result getpublishedoffer.Result
	err    error
}

func (s *stubGetPublishedOfferUseCase) Handle(_ context.Context, _ getpublishedoffer.Query) (getpublishedoffer.Result, error) {
	return s.result, s.err
}

// newOffersTestRouter mirrors the production router split: a fully
// anonymous public endpoint for published offers, and a private group
// (JWT + CurrentUserUUID) for offer reads/writes. There is no middleware
// resolving the principal's mutable profile or gating by role — both
// the ownership check and the write-role gate live in the domain
// offer.Manager, reached through the real application command/query
// handlers wired here.
func newOffersTestRouter(jwtSvc *auth.Service, offers *stubOfferRepo, users stubUserFinder, publicUC getpublishedoffer.UseCase, flights *stubOfferFlightRepo) http.Handler {
	return newOffersTestRouterWithAirlines(jwtSvc, offers, users, publicUC, flights, &stubAirlineRepo{})
}

// newOffersTestRouterWithAirlines — newOffersTestRouter со справочником
// авиакомпаний airlines.
func newOffersTestRouterWithAirlines(jwtSvc *auth.Service, offers *stubOfferRepo, users stubUserFinder, publicUC getpublishedoffer.UseCase, flights *stubOfferFlightRepo, airlines *stubAirlineRepo) http.Handler {
	return newOffersTestRouterWithDirectories(jwtSvc, offers, users, publicUC, flights, airlines, stubAirportRepo{})
}

// newOffersTestRouterWithDirectories — newOffersTestRouter со справочниками
// авиакомпаний airlines и аэропортов airports.
func newOffersTestRouterWithDirectories(jwtSvc *auth.Service, offers *stubOfferRepo, users stubUserFinder, publicUC getpublishedoffer.UseCase, flights *stubOfferFlightRepo, airlines *stubAirlineRepo, airports stubAirportRepo) http.Handler {
	validate := validator.New(validator.WithRequiredStructEnabled())

	offerManager := offer.NewManager(offers, stubAgencyRepo{})
	offerFlightManager := flight.NewManager(flights, airports, airlines)
	userFinder := user.NewFinder(users)

	createApp := createoffer.NewHandler(offerManager, offerFlightManager, nil, userFinder, noopTxManager{})
	createH := createofferhttp.NewHandler(createApp, validate)

	listApp := listoffers.NewHandler(offers, userFinder)
	listH := listoffershttp.NewHandler(listApp, validate)

	updateApp := updateoffer.NewHandler(offerManager, offerFlightManager, nil, userFinder, noopTxManager{})
	updateH := updateofferhttp.NewHandler(updateApp, validate)

	getApp := getoffer.NewHandler(offerManager, flights, stubOfferHotelFinder{}, airlines, airports, userFinder)
	getH := getofferhttp.NewHandler(getApp)

	publicH := getpublishedofferhttp.NewHandler(publicUC)

	r := chi.NewRouter()
	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/public/offers/{uuid}", publicH.Handle)

		api.Group(func(priv chi.Router) {
			priv.Use(custommw.JWT(jwtSvc))
			priv.Use(custommw.CurrentUserUUID)

			priv.Get("/offers", listH.Handle)
			priv.Post("/offers", createH.Handle)
			priv.Get("/offers/{uuid}", getH.Handle)
			priv.Patch("/offers/{uuid}", updateH.Handle)
		})
	})
	return r
}

func TestOffersHTTP_CreateOffer_NoToken_Returns401(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	offers := &stubOfferRepo{}
	r := newOffersTestRouter(jwtSvc, offers, stubUserFinder{}, &stubGetPublishedOfferUseCase{}, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/offers", strings.NewReader(`{}`))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestOffersHTTP_CreateOffer_RoleUser_Returns403(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	userUUID := uuid.New()
	token, err := jwtSvc.Issue(userUUID)
	require.NoError(t, err)

	users := stubUserFinder{record: &user.Record{
		ID: 1, Uuid: userUUID, Roles: []string{string(user.RoleUser)}, AgencyID: 1,
	}}
	offers := &stubOfferRepo{}
	r := newOffersTestRouter(jwtSvc, offers, users, &stubGetPublishedOfferUseCase{}, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/offers",
		strings.NewReader(`{"title":"Test","description":"d","status":"draft"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusForbidden, rr.Code, "the domain OfferManager must reject the write before persisting anything")
}

func TestOffersHTTP_CreateOffer_RoleAgent_Returns201(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	userUUID := uuid.New()
	token, err := jwtSvc.Issue(userUUID)
	require.NoError(t, err)

	users := stubUserFinder{record: &user.Record{
		ID: 1, Uuid: userUUID, Roles: []string{string(user.RoleAgent)}, AgencyID: 3,
	}}
	offers := &stubOfferRepo{storeID: 1}
	r := newOffersTestRouter(jwtSvc, offers, users, &stubGetPublishedOfferUseCase{}, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/offers",
		strings.NewReader(`{"title":"Test","description":"d","status":"draft"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
}

func TestOffersHTTP_CreateOffer_WithFlights_Returns201_AndReplacesFlights(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	userUUID := uuid.New()
	token, err := jwtSvc.Issue(userUUID)
	require.NoError(t, err)

	users := stubUserFinder{record: &user.Record{
		ID: 1, Uuid: userUUID, Roles: []string{string(user.RoleAgent)}, AgencyID: 3,
	}}
	offers := &stubOfferRepo{storeID: 9}
	flights := &stubOfferFlightRepo{}
	r := newOffersTestRouter(jwtSvc, offers, users, &stubGetPublishedOfferUseCase{}, flights)

	body := `{"title":"Test","description":"d","status":"draft","flights":[{"price":"15000","currency":"RUB","segments":[
		{"airline_id":1,"departure_airport_icao":"UUEE","arrival_airport_icao":"LFPG","departure_at":"2026-08-01T10:00:00","arrival_at":"2026-08-01T14:00:00"}
	]}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/offers", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusCreated, rr.Code, rr.Body.String())
	assert.True(t, flights.replaceCalled)
	assert.Equal(t, 9, flights.replacedOfferID)
	require.Len(t, flights.replacedFlights, 1)
	assert.Equal(t, "UUEE", flights.replacedFlights[0].DepartureAirportICAO())
	assert.Equal(t, "LFPG", flights.replacedFlights[0].ArrivalAirportICAO())
}

func TestOffersHTTP_CreateOffer_InvalidFlightSegments_Returns400_NeverStores(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	userUUID := uuid.New()
	token, err := jwtSvc.Issue(userUUID)
	require.NoError(t, err)

	users := stubUserFinder{record: &user.Record{
		ID: 1, Uuid: userUUID, Roles: []string{string(user.RoleAgent)}, AgencyID: 3,
	}}
	offers := &stubOfferRepo{storeID: 9}
	flights := &stubOfferFlightRepo{}
	r := newOffersTestRouter(jwtSvc, offers, users, &stubGetPublishedOfferUseCase{}, flights)

	// arrival_at before departure_at violates the domain chronology
	// invariant, surfaced as a 400 by apperror.ErrValidation.
	body := `{"title":"Test","description":"d","status":"draft","flights":[{"price":"15000","currency":"RUB","segments":[
		{"airline_id":1,"departure_airport_icao":"UUEE","arrival_airport_icao":"LFPG","departure_at":"2026-08-01T14:00:00","arrival_at":"2026-08-01T10:00:00"}
	]}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/offers", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.False(t, flights.replaceCalled)
}

func TestOffersHTTP_ListOffers_NoToken_Returns401(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	offers := &stubOfferRepo{}
	r := newOffersTestRouter(jwtSvc, offers, stubUserFinder{}, &stubGetPublishedOfferUseCase{}, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/offers", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code, "the offer list is a private endpoint — no JWT means no access")
}

func TestOffersHTTP_ListOffers_RoleUser_ScopesToOwnAgency(t *testing.T) {
	// ROLE_USER is read-only but not visibility-restricted: it sees the
	// same set of offers (any status) as agency staff, within its own
	// agency.
	jwtSvc := newTestJWTService(t)
	userUUID := uuid.New()
	token, err := jwtSvc.Issue(userUUID)
	require.NoError(t, err)

	users := stubUserFinder{record: &user.Record{
		ID: 1, Uuid: userUUID, Roles: []string{string(user.RoleUser)}, AgencyID: 2,
	}}
	offers := &stubOfferRepo{}
	r := newOffersTestRouter(jwtSvc, offers, users, &stubGetPublishedOfferUseCase{}, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/offers", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	require.NotNil(t, offers.gotFilter.AgencyID)
	assert.Equal(t, 2, *offers.gotFilter.AgencyID)
}

func TestOffersHTTP_ListOffers_RoleAgent_ScopesToOwnAgency(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	userUUID := uuid.New()
	token, err := jwtSvc.Issue(userUUID)
	require.NoError(t, err)

	users := stubUserFinder{record: &user.Record{
		ID: 1, Uuid: userUUID, Roles: []string{string(user.RoleAgent)}, AgencyID: 7,
	}}
	offers := &stubOfferRepo{}
	r := newOffersTestRouter(jwtSvc, offers, users, &stubGetPublishedOfferUseCase{}, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/offers", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	require.NotNil(t, offers.gotFilter.AgencyID)
	assert.Equal(t, 7, *offers.gotFilter.AgencyID)
}

func TestOffersHTTP_GetPublicOffer_Published_Returns200NoAuth(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	id := uuid.New()
	publicUC := &stubGetPublishedOfferUseCase{result: getpublishedoffer.Result{ID: 1, UUID: id, AgencyID: 5}}
	r := newOffersTestRouter(jwtSvc, &stubOfferRepo{}, stubUserFinder{}, publicUC, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/offers/"+id.String(), nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code, "a published offer must be readable without any Authorization header")
}

func TestOffersHTTP_GetPublicOffer_NotPublished_Returns404(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	id := uuid.New()
	publicUC := &stubGetPublishedOfferUseCase{err: offer.ErrNotFound}
	r := newOffersTestRouter(jwtSvc, &stubOfferRepo{}, stubUserFinder{}, publicUC, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/offers/"+id.String(), nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestOffersHTTP_GetPublicOffer_WithFlights_IncludesComputedDurations(t *testing.T) {
	jwtSvc := newTestJWTService(t)
	id := uuid.New()
	base := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	publicUC := &stubGetPublishedOfferUseCase{result: getpublishedoffer.Result{
		ID: 1, UUID: id, AgencyID: 5,
		// Result carries an already-computed projection (see
		// getpublishedoffer.Handler.toFlightResults) — this stub bypasses
		// the real handler, so the durations/layover below are supplied
		// pre-computed rather than derived from flight.Flight.
		Flights: []getpublishedoffer.FlightResult{{
			ID:                   1,
			DepartureAirportICAO: "UUEE",
			ArrivalAirportICAO:   "LFPG",
			TotalDurationSeconds: 21600,
			Segments: []getpublishedoffer.FlightSegmentResult{
				{DepartureAirportICAO: "UUEE", ArrivalAirportICAO: "UUDD", DepartureAt: base, ArrivalAt: base.Add(2 * time.Hour), DurationSeconds: 7200},
				{DepartureAirportICAO: "UUDD", ArrivalAirportICAO: "LFPG", DepartureAt: base.Add(3 * time.Hour), ArrivalAt: base.Add(6 * time.Hour), DurationSeconds: 10800},
			},
			Layovers: []getpublishedoffer.LayoverResult{
				{AirportICAO: "UUDD", DurationSeconds: 3600},
			},
		}},
	}}
	r := newOffersTestRouter(jwtSvc, &stubOfferRepo{}, stubUserFinder{}, publicUC, &stubOfferFlightRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/offers/"+id.String(), nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	body := rr.Body.String()
	assert.Contains(t, body, `"departure_airport_icao":"UUEE"`)
	assert.Contains(t, body, `"arrival_airport_icao":"LFPG"`)
	assert.Contains(t, body, `"total_duration_seconds":21600`)
	assert.Contains(t, body, `"airport_icao":"UUDD"`)
	assert.Contains(t, body, `"duration_seconds":3600`)
}
