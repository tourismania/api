package application_test

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	createoffer "api/internal/application/command/create_offer"
	updateoffer "api/internal/application/command/update_offer"
	getoffer "api/internal/application/query/get_offer"
	getpublishedoffer "api/internal/application/query/get_published_offer"
	getroomcategories "api/internal/application/query/get_room_categories"
	listoffers "api/internal/application/query/list_offers"
	searchhotels "api/internal/application/query/search_hotels"
	"api/internal/domain/agency"
	"api/internal/domain/offer"
	"api/internal/domain/offer/flight"
	"api/internal/domain/offer/hotel"
	"api/internal/domain/user"
	"api/internal/infrastructure/persistence/postgres"
	"api/internal/infrastructure/persistence/postgres/db"
	pgrepo "api/internal/infrastructure/persistence/postgres/repository"
	pgtx "api/internal/infrastructure/persistence/postgres/txmanager"
	getroomcategorieshttp "api/internal/presentation/http/api/v1/hotel/get_room_categories"
	searchhotelshttp "api/internal/presentation/http/api/v1/hotel/search"
	createhttp "api/internal/presentation/http/api/v1/offer/create"
	gethttp "api/internal/presentation/http/api/v1/offer/get"
	publichttp "api/internal/presentation/http/api/v1/offer/get_published"
	listhttp "api/internal/presentation/http/api/v1/offer/list"
	updatehttp "api/internal/presentation/http/api/v1/offer/update"
	custommw "api/internal/presentation/http/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const offersPath = "/api/v1/offers"

func newOfferHotelsHTTPEnv(t *testing.T) hotelHTTPEnv {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL не задан")
	}
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	q := db.New(pool)
	agencies := pgrepo.NewAgencyRepository(q)
	users := pgrepo.NewUserRepository(q)
	dir := pgrepo.NewHotelRepository(q)
	jwt := newTestJWTService(t)
	records := usersByUUID{}

	seed := func() (int, string) {
		agencyID, err := agencies.Store(ctx, agency.Agency{
			UUID: uuid.New(), Name: "Отели оффера " + uuid.NewString(), Status: agency.StatusActive, CreatedAt: time.Now(),
		})
		require.NoError(t, err)
		userID, err := users.Store(ctx, user.User{FirstName: "Test", LastName: "Agent",
			Email: uuid.NewString() + "@example.com", AgencyID: agencyID}, "hashed:secret")
		require.NoError(t, err)
		id := uuid.New()
		records[id] = &user.Record{ID: *userID, AgencyID: agencyID, Roles: []string{string(user.RoleAgent)}}
		token, err := jwt.Issue(id)
		require.NoError(t, err)
		t.Cleanup(func() {
			for _, sql := range []string{
				"DELETE FROM offers WHERE agency_id = $1",
				"DELETE FROM hotel_room_categories WHERE hotel_id IN (SELECT id FROM hotels WHERE agency_id = $1)",
				"DELETE FROM hotels WHERE agency_id = $1",
				"DELETE FROM users WHERE agency_id = $1",
				"DELETE FROM agencies WHERE id = $1",
			} {
				_, err := pool.Exec(ctx, sql, agencyID)
				require.NoError(t, err)
			}
		})
		return agencyID, token
	}

	a, tokenA := seed()
	b, tokenB := seed()
	finder := user.NewFinder(records)
	offers := pgrepo.NewOfferRepository(q)
	positions := pgrepo.NewOfferHotelRepository(q)
	flights := pgrepo.NewOfferFlightRepository(q)
	airports := pgrepo.NewAirportRepository(q, pool)
	airlines := pgrepo.NewAirlineRepository(q)
	offerManager := offer.NewManager(offers, agencies)
	hotelManager := hotel.NewManager(positions, dir)
	flightManager := flight.NewManager(flights, airports, airlines)
	tx := pgtx.New(pool)
	v := validator.New(validator.WithRequiredStructEnabled())

	r := chi.NewRouter()
	r.Get("/api/v1/public/offers/{uuid}", publichttp.NewHandler(getpublishedoffer.NewHandler(offers, flights, positions, airlines, airports)).Handle)
	r.Group(func(priv chi.Router) {
		priv.Use(custommw.JWT(jwt), custommw.CurrentUserUUID)
		priv.Post(offersPath, createhttp.NewHandler(createoffer.NewHandler(offerManager, flightManager, hotelManager, finder, tx), v).Handle)
		priv.Patch(offersPath+"/{uuid}", updatehttp.NewHandler(updateoffer.NewHandler(offerManager, flightManager, hotelManager, finder, tx), v).Handle)
		priv.Get(offersPath+"/{uuid}", gethttp.NewHandler(getoffer.NewHandler(offerManager, flights, positions, airlines, airports, finder)).Handle)
		priv.Get(offersPath, listhttp.NewHandler(listoffers.NewHandler(offers, finder), v).Handle)
		priv.Get("/api/v1/hotels", searchhotelshttp.NewHandler(searchhotels.NewHandler(dir, finder), v).Handle)
		priv.Get("/api/v1/hotels/{id}/room-categories", getroomcategorieshttp.NewHandler(getroomcategories.NewHandler(dir, finder)).Handle)
	})
	return hotelHTTPEnv{router: r, repo: dir, pool: pool, agencyA: a, agencyB: b, tokenA: tokenA, tokenB: tokenB}
}

type hotelJSON = map[string]any

func hotelRequest(t *testing.T, e hotelHTTPEnv, method, path, token string, body any, status int) hotelJSON {
	t.Helper()
	payload, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	require.Equal(t, status, rec.Code, rec.Body.String())
	var result hotelJSON
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	return result
}

func offerHotelJSON() hotelJSON {
	return hotelJSON{
		"name": "  Отель в оффере  ", "stars": 0, "check_in": "2026-05-14",
		"check_out": "2026-05-17", "price": "45000", "currency": "RUB",
	}
}

func offerHotelReferences(hotelID, roomID int) hotelJSON {
	h := offerHotelJSON()
	h["hotel_id"], h["room_category_id"] = hotelID, roomID
	return h
}

func newOfferHotelJSON(name string) hotelJSON {
	h := offerHotelJSON()
	h["new_hotel"] = hotelJSON{"name": name, "stars": 5, "address": "Адрес справочника"}
	h["new_room_category"] = hotelJSON{"name": "Family Suite"}
	return h
}

func offerHotelBody(hotels ...hotelJSON) hotelJSON {
	return hotelJSON{"title": "Тур", "status": "draft", "hotels": hotels}
}

func decodedOfferHotels(t *testing.T, body hotelJSON, count int) []hotelJSON {
	t.Helper()
	items, ok := body["hotels"].([]any)
	require.True(t, ok, "body: %v", body)
	require.Len(t, items, count)
	out := make([]hotelJSON, 0, len(items))
	for _, item := range items {
		out = append(out, item.(hotelJSON))
	}
	return out
}

func TestOfferHotelsHTTP_StoredFieldsPatchAndPublic(t *testing.T) {
	e := newOfferHotelsHTTPEnv(t)
	h := newOfferHotelJSON("Rixos Premium Belek")
	fields := hotelJSON{
		"address": "Адрес оффера", "description": "  <отель>\n«описание» &  ",
		"photo_urls": []string{"https://example.com/1.jpg", "https://example.com/2.jpg"},
		"room_name":  "Семейный", "room_description": "Описание номера",
		"room_photo_urls": []string{"https://example.com/room.jpg"},
		"manager_comment": "Для семьи", "service_fee": "15", "service_fee_currency": "USD",
	}
	maps.Copy(h, fields)
	post := offerHotelBody(h, newOfferHotelJSON("Другой отель"))
	post["status"] = "published"
	created := hotelRequest(t, e, "POST", offersPath, e.tokenA, post, 201)
	require.Len(t, created, 2)
	uuidStr := created["uuid"].(string)
	path := offersPath + "/" + uuidStr
	items := decodedOfferHotels(t, hotelRequest(t, e, "GET", path, e.tokenA, nil, 200), 2)
	first, second := items[0], items[1]
	require.Equal(t, "Отель в оффере", first["name"])
	require.Equal(t, float64(0), first["stars"])
	require.Equal(t, "45000.00", first["price"])
	require.Equal(t, "15.00", first["service_fee"])
	require.Equal(t, "USD", first["service_fee_currency"])
	require.Equal(t, "2026-05-14", first["check_in"])
	require.Equal(t, fields["description"], first["description"])
	require.Equal(t, fields["address"], first["address"])
	require.Equal(t, []any{"https://example.com/1.jpg", "https://example.com/2.jpg"}, first["photo_urls"])
	require.Equal(t, []any{"https://example.com/room.jpg"}, first["room_photo_urls"])
	require.Equal(t, "", second["address"])
	require.Nil(t, second["service_fee"])
	require.Equal(t, []any{}, second["photo_urls"])
	search := e.searchOK(t, e.tokenA, "search=Rixos")
	require.Len(t, search.Data, 1)
	require.Equal(t, first["hotel_id"], search.Data[0]["id"])
	require.Equal(t, float64(5), search.Data[0]["stars"])
	require.Equal(t, "Адрес справочника", search.Data[0]["address"])
	require.Equal(t, items, decodedOfferHotels(t, hotelRequest(t, e, "GET", "/api/v1/public/offers/"+uuidStr, "", nil, 200), 2))
	list := hotelRequest(t, e, "GET", offersPath, e.tokenA, nil, 200)
	require.NotContains(t, list["data"].([]any)[0], "hotels")

	// Второй оффер с тем же отелем хранит собственное описание.
	same := offerHotelReferences(int(first["hotel_id"].(float64)), int(first["room_category_id"].(float64)))
	same["description"] = "Для бизнеса"
	other := hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(same), 201)
	otherPath := offersPath + "/" + other["uuid"].(string)
	otherItem := decodedOfferHotels(t, hotelRequest(t, e, "GET", otherPath, e.tokenA, nil, 200), 1)[0]
	require.Equal(t, "Для бизнеса", otherItem["description"])
	require.Equal(t, fields["description"], decodedOfferHotels(t, hotelRequest(t, e, "GET", path, e.tokenA, nil, 200), 2)[0]["description"])

	patchItem := func(item hotelJSON) hotelJSON {
		input := offerHotelJSON()
		input["id"], input["hotel_id"], input["room_category_id"] = item["id"], item["hotel_id"], item["room_category_id"]
		return input
	}
	patchFirst, patchSecond := patchItem(first), patchItem(second)
	patchFirst["check_in"], patchFirst["description"] = "2026-05-15", "Новое описание"
	hotelRequest(t, e, "PATCH", path, e.tokenA, hotelJSON{"hotels": []hotelJSON{patchSecond, patchFirst}}, 200)
	reordered := decodedOfferHotels(t, hotelRequest(t, e, "GET", path, e.tokenA, nil, 200), 2)
	require.Equal(t, second["id"], reordered[0]["id"])
	require.Equal(t, first["id"], reordered[1]["id"])
	require.Equal(t, "2026-05-15", reordered[1]["check_in"])
	require.Equal(t, "Новое описание", reordered[1]["description"])
	require.Nil(t, reordered[1]["service_fee"])
	require.Equal(t, "", reordered[1]["manager_comment"])

	hotelRequest(t, e, "PATCH", path, e.tokenA, hotelJSON{"hotels": []hotelJSON{patchFirst, newOfferHotelJSON("Плюс отель")}}, 200)
	next := decodedOfferHotels(t, hotelRequest(t, e, "GET", path, e.tokenA, nil, 200), 2)
	require.Equal(t, first["id"], next[0]["id"])
	require.NotEqual(t, second["id"], next[1]["id"])

	for _, bad := range []struct {
		items   []hotelJSON
		message string
	}{
		{[]hotelJSON{patchItem(otherItem)}, "offer hotel not found"},
		{[]hotelJSON{patchFirst, patchFirst}, "duplicate offer hotel id"},
	} {
		err := hotelRequest(t, e, "PATCH", path, e.tokenA, hotelJSON{"title": "откат", "hotels": bad.items}, 400)
		require.Contains(t, err["error"], bad.message)
	}
	hotelRequest(t, e, "PATCH", path, e.tokenA, hotelJSON{"description": "новое поле"}, 200)
	hotelRequest(t, e, "PATCH", path, e.tokenA, hotelJSON{"hotels": nil}, 200)
	unchanged := hotelRequest(t, e, "GET", path, e.tokenA, nil, 200)
	require.Equal(t, "Тур", unchanged["title"])
	require.Equal(t, next, decodedOfferHotels(t, unchanged, 2))
	hotelRequest(t, e, "PATCH", path, e.tokenA, hotelJSON{"hotels": []hotelJSON{}}, 200)
	decodedOfferHotels(t, hotelRequest(t, e, "GET", path, e.tokenA, nil, 200), 0)
	require.Len(t, e.searchOK(t, e.tokenA, "search=Rixos").Data, 1)
}

func TestOfferHotelsHTTP_DirectoryReferencesAndRollback(t *testing.T) {
	e := newOfferHotelsHTTPEnv(t)
	h := e.insertHotel(t, e.agencyA, "Hilton", 3, "")
	c := e.insertCategory(t, h, "Standard")
	foreign := e.insertHotel(t, e.agencyB, "Foreign", 5, "")
	foreignRoom := e.insertCategory(t, foreign, "Suite")
	for _, bad := range []struct {
		hotel   hotelJSON
		message string
	}{
		{offerHotelReferences(foreign, foreignRoom), "unknown hotel"},
		{offerHotelReferences(99999999, foreignRoom), "unknown hotel"},
		{offerHotelReferences(h, foreignRoom), "unknown room category"},
	} {
		got := hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(bad.hotel), 400)
		require.Contains(t, got["error"], bad.message)
	}
	ref := offerHotelReferences(h, c)
	created := hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(ref), 201)
	path := offersPath + "/" + created["uuid"].(string)
	saved := decodedOfferHotels(t, hotelRequest(t, e, "GET", path, e.tokenA, nil, 200), 1)[0]

	newCat := offerHotelReferences(h, c)
	delete(newCat, "room_category_id")
	newCat["new_room_category"] = hotelJSON{"name": "STANDARD"}
	got := hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(newCat), 400)
	require.Contains(t, got["error"], "already has a room category")
	newCat["new_room_category"] = hotelJSON{"name": "Deluxe"}
	got = hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(newCat, newCat), 400)
	require.Contains(t, got["error"], "already has a room category")
	hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(newCat), 201)

	e.markDeleted(t, "hotel_room_categories", c)
	got = hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(ref), 400)
	require.Contains(t, got["error"], "unknown room category")
	e.markDeleted(t, "hotels", h)
	got = hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(ref), 400)
	require.Contains(t, got["error"], "unknown hotel")
	ref["id"] = saved["id"]
	hotelRequest(t, e, "PATCH", path, e.tokenA, hotelJSON{"hotels": []hotelJSON{ref}}, 200)
	require.Equal(t, saved, decodedOfferHotels(t, hotelRequest(t, e, "GET", path, e.tokenA, nil, 200), 1)[0])

	badHotel := offerHotelReferences(foreign, foreignRoom)
	hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(newOfferHotelJSON("Rollback Hotel"), badHotel), 400)
	require.Empty(t, e.searchOK(t, e.tokenA, "search=Rollback").Data)
	post := offerHotelBody(newOfferHotelJSON("Flight Error Hotel"))
	post["flights"] = []hotelJSON{{"price": "100", "currency": "RUB", "segments": []hotelJSON{
		{"departure_airport_icao": "XXXX", "arrival_airport_icao": "ZZZZ", "departure_at": "2026-05-14T12:00:00", "arrival_at": "2026-05-14T14:00:00", "airline_id": 1},
	}}}
	hotelRequest(t, e, "POST", offersPath, e.tokenA, post, 400)
	require.Empty(t, e.searchOK(t, e.tokenA, "search=Flight+Error").Data)
}

func TestOfferHotelsHTTP_Validation(t *testing.T) {
	e := newOfferHotelsHTTPEnv(t)
	for _, tt := range []struct {
		name                 string
		changes              hotelJSON
		field, rule, message string
	}{
		{"нет звёзд", hotelJSON{"stars": nil}, "Stars", "required", ""},
		{"отрицательные звёзды", hotelJSON{"stars": -1}, "Stars", "min", ""},
		{"много звёзд", hotelJSON{"stars": 6}, "Stars", "max", ""},
		{"дробные звёзды", hotelJSON{"stars": 3.5}, "", "", "wrong type"},
		{"звёзды строкой", hotelJSON{"stars": "3"}, "", "", "wrong type"},
		{"пустое название", hotelJSON{"name": " "}, "Name", "required", ""},
		{"длинное название", hotelJSON{"name": strings.Repeat("Ж", 201)}, "Name", "max", ""},
		{"длинный адрес", hotelJSON{"address": strings.Repeat("Ж", 501)}, "Address", "max", ""},
		{"длинное описание", hotelJSON{"room_description": strings.Repeat("Ж", 2001)}, "RoomDescription", "max", ""},
		{"контрольный символ", hotelJSON{"manager_comment": "а\x00"}, "ManagerComment", "text", ""},
		{"ссылка", hotelJSON{"room_photo_urls": []string{"https://example.com/a.jpg", "/b.jpg"}}, "RoomPhotoURLs[1]", "url", ""},
		{"нет заезда", hotelJSON{"check_in": nil}, "CheckIn", "required", ""},
		{"нет выезда", hotelJSON{"check_out": ""}, "CheckOut", "required", ""},
		{"неверная дата", hotelJSON{"check_in": "2026-02-30"}, "", "", "invalid date value"},
		{"порядок дат", hotelJSON{"check_out": "2026-05-14"}, "", "", "hotel check-out must be strictly after check-in"},
		{"число вместо цены", hotelJSON{"price": 3}, "", "", "wrong type"},
		{"неверная цена", hotelJSON{"price": "-1"}, "Price", "money", ""},
		{"неверная валюта", hotelJSON{"currency": "XXX"}, "Currency", "currency", ""},
		{"нет валюты сбора", hotelJSON{"service_fee": "1"}, "ServiceFeeCurrency", "required_with", ""},
		{"нет суммы сбора", hotelJSON{"service_fee_currency": "RUB"}, "ServiceFee", "required_with", ""},
		{"два способа отеля", hotelJSON{"hotel_id": 1}, "HotelID", "excluded_with", ""},
		{"два способа номера", hotelJSON{"room_category_id": 1}, "RoomCategoryID", "excluded_with", ""},
		{"нет отеля", hotelJSON{"new_hotel": nil}, "HotelID", "required_without", ""},
		{"нет номера", hotelJSON{"new_room_category": nil}, "RoomCategoryID", "required_without", ""},
		{"пустой новый отель", hotelJSON{"new_hotel": hotelJSON{"name": " ", "stars": 5}}, "Name", "required", ""},
		{"лишнее поле", hotelJSON{"occupancy_type": "DBL"}, "", "", "unknown field"},
		{"поле модели web", hotelJSON{"hotelId": 1}, "", "", "unknown field"},
		{"id при создании", hotelJSON{"id": 123}, "", "", "offer hotel not found"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newOfferHotelJSON("Validation Hotel")
			maps.Copy(h, tt.changes)
			body := hotelRequest(t, e, "POST", offersPath, e.tokenA, offerHotelBody(h), 400)
			if tt.field != "" {
				require.Equal(t, "validation failed", body["error"])
				require.Equal(t, tt.rule, body["meta"].(map[string]any)[tt.field], body)
			} else {
				require.Contains(t, body["error"], tt.message)
			}
		})
	}
	require.Empty(t, e.searchOK(t, e.tokenA, "search=Validation").Data)
	for _, post := range []hotelJSON{
		{"title": "Без отелей", "status": "draft"},
		{"title": "Без отелей", "status": "draft", "hotels": nil},
		{"title": "Без отелей", "status": "draft", "hotels": []hotelJSON{}},
	} {
		created := hotelRequest(t, e, "POST", offersPath, e.tokenA, post, 201)
		decodedOfferHotels(t, hotelRequest(t, e, "GET", offersPath+"/"+created["uuid"].(string), e.tokenA, nil, 200), 0)
	}
}
