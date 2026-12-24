CREATE TABLE offer_hotels (
    id                   serial   PRIMARY KEY,
    offer_id             int      NOT NULL REFERENCES offers(id) ON DELETE CASCADE,
    position             int      NOT NULL,
    hotel_id             int      NOT NULL REFERENCES hotels(id),
    room_category_id     int      NOT NULL REFERENCES hotel_room_categories(id),
    name                 text     NOT NULL,
    stars                smallint NOT NULL,
    address              text     NOT NULL DEFAULT '',
    description          text     NOT NULL DEFAULT '',
    room_name            text     NOT NULL DEFAULT '',
    room_description     text     NOT NULL DEFAULT '',
    manager_comment      text     NOT NULL DEFAULT '',
    check_in             date     NOT NULL,
    check_out            date     NOT NULL,
    price_minor          bigint   NOT NULL,
    currency             char(3)  NOT NULL,
    service_fee_minor    bigint   NULL,
    service_fee_currency char(3)  NULL,
    photo_urls           text[]   NOT NULL DEFAULT '{}',
    room_photo_urls      text[]   NOT NULL DEFAULT '{}'
);

CREATE INDEX offer_hotels_offer_id_idx ON offer_hotels (offer_id);

COMMENT ON TABLE offer_hotels IS 'Отели в составе оффера со своими полями проживания';
COMMENT ON COLUMN offer_hotels.id IS 'Постоянный идентификатор позиции';
COMMENT ON COLUMN offer_hotels.offer_id IS 'Оффер, в который входит позиция';
COMMENT ON COLUMN offer_hotels.position IS 'Порядок позиции в оффере';
COMMENT ON COLUMN offer_hotels.hotel_id IS 'Ссылка на отель из справочника агентства';
COMMENT ON COLUMN offer_hotels.room_category_id IS 'Ссылка на категорию номера из справочника';
COMMENT ON COLUMN offer_hotels.name IS 'Название отеля в оффере';
COMMENT ON COLUMN offer_hotels.stars IS 'Число звёзд в оффере, от 0 до 5';
COMMENT ON COLUMN offer_hotels.address IS 'Адрес отеля в оффере';
COMMENT ON COLUMN offer_hotels.description IS 'Описание отеля в оффере';
COMMENT ON COLUMN offer_hotels.room_name IS 'Название номера в оффере';
COMMENT ON COLUMN offer_hotels.room_description IS 'Описание номера в оффере';
COMMENT ON COLUMN offer_hotels.manager_comment IS 'Комментарий менеджера для клиента';
COMMENT ON COLUMN offer_hotels.check_in IS 'Календарная дата заезда';
COMMENT ON COLUMN offer_hotels.check_out IS 'Календарная дата выезда';
COMMENT ON COLUMN offer_hotels.price_minor IS 'Полная цена проживания в минимальных единицах валюты';
COMMENT ON COLUMN offer_hotels.currency IS 'Код валюты цены ISO 4217';
COMMENT ON COLUMN offer_hotels.service_fee_minor IS 'Сервисный сбор в минимальных единицах валюты; NULL — сбор не указан';
COMMENT ON COLUMN offer_hotels.service_fee_currency IS 'Код валюты сбора ISO 4217; NULL — сбор не указан';
COMMENT ON COLUMN offer_hotels.photo_urls IS 'Ссылки на фото отеля в порядке показа';
COMMENT ON COLUMN offer_hotels.room_photo_urls IS 'Ссылки на фото номера в порядке показа';
