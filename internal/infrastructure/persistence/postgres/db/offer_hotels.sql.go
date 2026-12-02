package db

import (
	"context"
	"time"
)

// Позиционные версии запросов из queries/offer_hotels.sql.
const insertOfferHotelSQL = `INSERT INTO offer_hotels (
    offer_id, position, hotel_id, room_category_id, name, stars, address, description,
    room_name, room_description, manager_comment, check_in, check_out, price_minor,
    currency, service_fee_minor, service_fee_currency, photo_urls, room_photo_urls
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19
) RETURNING id`

// InsertOfferHotelParams — значения столбцов новой позиции.
type InsertOfferHotelParams struct {
	OfferID            int32
	Position           int32
	HotelID            int32
	RoomCategoryID     int32
	Name               string
	Stars              int16
	Address            string
	Description        string
	RoomName           string
	RoomDescription    string
	ManagerComment     string
	CheckIn            time.Time
	CheckOut           time.Time
	PriceMinor         int64
	Currency           string
	ServiceFeeMinor    *int64
	ServiceFeeCurrency *string
	PhotoURLs          []string
	RoomPhotoURLs      []string
}

// InsertOfferHotel сохраняет позицию и возвращает её id.
func (q *Queries) InsertOfferHotel(ctx context.Context, arg InsertOfferHotelParams) (int32, error) {
	var id int32
	err := q.db.QueryRow(ctx, insertOfferHotelSQL,
		arg.OfferID,
		arg.Position,
		arg.HotelID,
		arg.RoomCategoryID,
		arg.Name,
		arg.Stars,
		arg.Address,
		arg.Description,
		arg.RoomName,
		arg.RoomDescription,
		arg.ManagerComment,
		arg.CheckIn,
		arg.CheckOut,
		arg.PriceMinor,
		arg.Currency,
		arg.ServiceFeeMinor,
		arg.ServiceFeeCurrency,
		arg.PhotoURLs,
		arg.RoomPhotoURLs,
	).Scan(&id)
	return id, err
}

const updateOfferHotelSQL = `UPDATE offer_hotels SET
    position = $2,
    hotel_id = $3,
    room_category_id = $4,
    name = $5,
    stars = $6,
    address = $7,
    description = $8,
    room_name = $9,
    room_description = $10,
    manager_comment = $11,
    check_in = $12,
    check_out = $13,
    price_minor = $14,
    currency = $15,
    service_fee_minor = $16,
    service_fee_currency = $17,
    photo_urls = $18,
    room_photo_urls = $19
WHERE id = $20 AND offer_id = $1`

// UpdateOfferHotelParams — новые поля позиции с её id и id оффера.
type UpdateOfferHotelParams struct {
	OfferID            int32
	Position           int32
	HotelID            int32
	RoomCategoryID     int32
	Name               string
	Stars              int16
	Address            string
	Description        string
	RoomName           string
	RoomDescription    string
	ManagerComment     string
	CheckIn            time.Time
	CheckOut           time.Time
	PriceMinor         int64
	Currency           string
	ServiceFeeMinor    *int64
	ServiceFeeCurrency *string
	PhotoURLs          []string
	RoomPhotoURLs      []string
	ID                 int32
}

// UpdateOfferHotel меняет поля и порядок позиции в её оффере.
func (q *Queries) UpdateOfferHotel(ctx context.Context, arg UpdateOfferHotelParams) error {
	_, err := q.db.Exec(ctx, updateOfferHotelSQL,
		arg.OfferID,
		arg.Position,
		arg.HotelID,
		arg.RoomCategoryID,
		arg.Name,
		arg.Stars,
		arg.Address,
		arg.Description,
		arg.RoomName,
		arg.RoomDescription,
		arg.ManagerComment,
		arg.CheckIn,
		arg.CheckOut,
		arg.PriceMinor,
		arg.Currency,
		arg.ServiceFeeMinor,
		arg.ServiceFeeCurrency,
		arg.PhotoURLs,
		arg.RoomPhotoURLs,
		arg.ID,
	)
	return err
}

const deleteOfferHotelsSQL = `DELETE FROM offer_hotels
WHERE offer_id = $1 AND id = ANY($2::int[])`

// DeleteOfferHotelsParams — оффер и идентификаторы удаляемых позиций.
type DeleteOfferHotelsParams struct {
	OfferID int32
	IDs     []int32
}

// DeleteOfferHotels удаляет перечисленные позиции указанного оффера.
func (q *Queries) DeleteOfferHotels(ctx context.Context, arg DeleteOfferHotelsParams) error {
	_, err := q.db.Exec(ctx, deleteOfferHotelsSQL, arg.OfferID, arg.IDs)
	return err
}

const listOfferHotelsByOfferIDSQL = `SELECT id, offer_id, position, hotel_id, room_category_id, name, stars, address, description,
    room_name, room_description, manager_comment, check_in, check_out, price_minor,
    currency, service_fee_minor, service_fee_currency, photo_urls, room_photo_urls
FROM offer_hotels
WHERE offer_id = $1
ORDER BY position, id`

// ListOfferHotelsByOfferIDRow — сохранённая позиция оффера.
type ListOfferHotelsByOfferIDRow struct {
	ID                 int32
	OfferID            int32
	Position           int32
	HotelID            int32
	RoomCategoryID     int32
	Name               string
	Stars              int16
	Address            string
	Description        string
	RoomName           string
	RoomDescription    string
	ManagerComment     string
	CheckIn            time.Time
	CheckOut           time.Time
	PriceMinor         int64
	Currency           string
	ServiceFeeMinor    *int64
	ServiceFeeCurrency *string
	PhotoURLs          []string
	RoomPhotoURLs      []string
}

// ListOfferHotelsByOfferID возвращает позиции в сохранённом порядке.
func (q *Queries) ListOfferHotelsByOfferID(ctx context.Context, offerID int32) ([]ListOfferHotelsByOfferIDRow, error) {
	rows, err := q.db.Query(ctx, listOfferHotelsByOfferIDSQL, offerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []ListOfferHotelsByOfferIDRow{}
	for rows.Next() {
		var row ListOfferHotelsByOfferIDRow
		if err := rows.Scan(
			&row.ID,
			&row.OfferID,
			&row.Position,
			&row.HotelID,
			&row.RoomCategoryID,
			&row.Name,
			&row.Stars,
			&row.Address,
			&row.Description,
			&row.RoomName,
			&row.RoomDescription,
			&row.ManagerComment,
			&row.CheckIn,
			&row.CheckOut,
			&row.PriceMinor,
			&row.Currency,
			&row.ServiceFeeMinor,
			&row.ServiceFeeCurrency,
			&row.PhotoURLs,
			&row.RoomPhotoURLs,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
