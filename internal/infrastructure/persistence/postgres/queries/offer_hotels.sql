-- name: InsertOfferHotel :one
INSERT INTO offer_hotels (
    offer_id, position, hotel_id, room_category_id, name, stars, address, description,
    room_name, room_description, manager_comment, check_in, check_out, price_minor,
    currency, service_fee_minor, service_fee_currency, photo_urls, room_photo_urls
) VALUES (
    sqlc.arg(offer_id), sqlc.arg(position), sqlc.arg(hotel_id), sqlc.arg(room_category_id), sqlc.arg(name), sqlc.arg(stars), sqlc.arg(address), sqlc.arg(description), sqlc.arg(room_name), sqlc.arg(room_description),
    sqlc.arg(manager_comment), sqlc.arg(check_in), sqlc.arg(check_out), sqlc.arg(price_minor), sqlc.arg(currency), sqlc.narg(service_fee_minor), sqlc.narg(service_fee_currency), sqlc.arg(photo_urls), sqlc.arg(room_photo_urls)
) RETURNING id;

-- name: UpdateOfferHotel :exec
UPDATE offer_hotels SET
    position = sqlc.arg(position),
    hotel_id = sqlc.arg(hotel_id),
    room_category_id = sqlc.arg(room_category_id),
    name = sqlc.arg(name),
    stars = sqlc.arg(stars),
    address = sqlc.arg(address),
    description = sqlc.arg(description),
    room_name = sqlc.arg(room_name),
    room_description = sqlc.arg(room_description),
    manager_comment = sqlc.arg(manager_comment),
    check_in = sqlc.arg(check_in),
    check_out = sqlc.arg(check_out),
    price_minor = sqlc.arg(price_minor),
    currency = sqlc.arg(currency),
    service_fee_minor = sqlc.narg(service_fee_minor),
    service_fee_currency = sqlc.narg(service_fee_currency),
    photo_urls = sqlc.arg(photo_urls),
    room_photo_urls = sqlc.arg(room_photo_urls)
WHERE id = sqlc.arg(id) AND offer_id = sqlc.arg(offer_id);

-- name: DeleteOfferHotels :exec
DELETE FROM offer_hotels
WHERE offer_id = sqlc.arg(offer_id) AND id = ANY(sqlc.arg(ids)::int[]);

-- name: ListOfferHotelsByOfferID :many
SELECT id, offer_id, position, hotel_id, room_category_id, name, stars, address, description,
    room_name, room_description, manager_comment, check_in, check_out, price_minor,
    currency, service_fee_minor, service_fee_currency, photo_urls, room_photo_urls
FROM offer_hotels
WHERE offer_id = sqlc.arg(offer_id)
ORDER BY position, id;
