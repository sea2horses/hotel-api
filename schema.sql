-- Esquema de Bruma del Pacífico. Idempotente: se ejecuta en cada arranque.

CREATE TABLE IF NOT EXISTS hotel (
    id        SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    name      TEXT NOT NULL,
    location  TEXT NOT NULL,
    address   TEXT NOT NULL,
    hours     TEXT NOT NULL,
    email     TEXT NOT NULL,
    phone     TEXT NOT NULL,
    socials   JSONB NOT NULL DEFAULT '[]'
);

CREATE TABLE IF NOT EXISTS rooms (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    category    TEXT NOT NULL,
    description TEXT NOT NULL,
    detail      TEXT NOT NULL,
    guests      INT  NOT NULL CHECK (guests > 0),
    price       NUMERIC(10,2) NOT NULL CHECK (price >= 0),
    area        INT  NOT NULL,
    bed         TEXT NOT NULL,
    image       TEXT NOT NULL,
    image_alt   TEXT NOT NULL,
    amenities   TEXT[] NOT NULL DEFAULT '{}',
    sort        INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS services (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    detail      TEXT,
    image       TEXT,
    image_alt   TEXT,
    sort        INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS offers (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    tag          TEXT NOT NULL,
    description  TEXT NOT NULL,
    conditions   TEXT[] NOT NULL DEFAULT '{}',
    room_id      TEXT NOT NULL REFERENCES rooms(id),
    image        TEXT NOT NULL,
    image_alt    TEXT NOT NULL,
    -- reglas aplicadas por la API
    min_nights   INT NOT NULL DEFAULT 1,
    exact_guests INT,                       -- NULL = cualquier cantidad
    discount_pct NUMERIC(5,2) NOT NULL,     -- 10 = 10 %
    only_night   INT,                       -- NULL = toda la estancia; 3 = solo la 3.ª noche
    sort         INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS reservations (
    id          BIGSERIAL PRIMARY KEY,
    code        TEXT UNIQUE NOT NULL,
    room_id     TEXT NOT NULL REFERENCES rooms(id),
    offer_id    TEXT REFERENCES offers(id),
    arrival     DATE NOT NULL,
    departure   DATE NOT NULL CHECK (departure > arrival),
    guests      INT  NOT NULL CHECK (guests > 0),
    name        TEXT NOT NULL,
    email       TEXT NOT NULL,
    phone       TEXT NOT NULL,
    requests    TEXT NOT NULL DEFAULT '',
    nights      INT  NOT NULL,
    subtotal    NUMERIC(10,2) NOT NULL,
    discount    NUMERIC(10,2) NOT NULL DEFAULT 0,
    total       NUMERIC(10,2) NOT NULL,
    status      TEXT NOT NULL DEFAULT 'confirmada' CHECK (status IN ('confirmada','cancelada')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS reservations_room_dates
    ON reservations (room_id, arrival, departure) WHERE status = 'confirmada';

CREATE TABLE IF NOT EXISTS contact_messages (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    email      TEXT NOT NULL,
    message    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
