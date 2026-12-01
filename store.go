package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schemaSQL string

//go:embed seed.sql
var seedSQL string

var (
	ErrNotFound    = errors.New("no encontrado")
	ErrUnavailable = errors.New("la habitación no está disponible en esas fechas")
)

type Store struct{ db *pgxpool.Pool }

// Migrate crea las tablas y carga el contenido del sitio (idempotente).
func (s *Store) Migrate(ctx context.Context) error {
	if _, err := s.db.Exec(ctx, schemaSQL); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	if _, err := s.db.Exec(ctx, seedSQL); err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	return nil
}

// ---------- contenido ----------

func (s *Store) Hotel(ctx context.Context) (Hotel, error) {
	var h Hotel
	err := s.db.QueryRow(ctx,
		`SELECT name, location, address, hours, email, phone, socials FROM hotel WHERE id = 1`).
		Scan(&h.Name, &h.Location, &h.Address, &h.Hours, &h.Email, &h.Phone, &h.Socials)
	return h, err
}

const roomCols = `id, name, category, description, detail, guests, price::float8, area, bed, image, image_alt, amenities`

func scanRoom(row pgx.Row) (Room, error) {
	var r Room
	err := row.Scan(&r.ID, &r.Name, &r.Category, &r.Description, &r.Detail, &r.Guests,
		&r.Price, &r.Area, &r.Bed, &r.Image, &r.ImageAlt, &r.Amenities)
	return r, err
}

func (s *Store) Rooms(ctx context.Context) ([]Room, error) {
	rows, err := s.db.Query(ctx, `SELECT `+roomCols+` FROM rooms ORDER BY sort`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Room, error) { return scanRoom(r) })
}

func (s *Store) Room(ctx context.Context, id string) (Room, error) {
	r, err := scanRoom(s.db.QueryRow(ctx, `SELECT `+roomCols+` FROM rooms WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// AvailableRooms devuelve las habitaciones con capacidad suficiente y sin reservas que se crucen.
func (s *Store) AvailableRooms(ctx context.Context, arrival, departure time.Time, guests int) ([]Room, error) {
	rows, err := s.db.Query(ctx, `
		SELECT `+roomCols+` FROM rooms r
		WHERE r.guests >= $3
		  AND NOT EXISTS (
		    SELECT 1 FROM reservations x
		    WHERE x.room_id = r.id AND x.status = 'confirmada'
		      AND x.arrival < $2 AND x.departure > $1)
		ORDER BY sort`, arrival, departure, guests)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Room, error) { return scanRoom(r) })
}

func (s *Store) Services(ctx context.Context) ([]Service, error) {
	rows, err := s.db.Query(ctx, `SELECT id, name, description, detail, image, image_alt FROM services ORDER BY sort`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Service, error) {
		var x Service
		err := r.Scan(&x.ID, &x.Name, &x.Description, &x.Detail, &x.Image, &x.ImageAlt)
		return x, err
	})
}

const offerCols = `id, name, tag, description, conditions, room_id, image, image_alt, min_nights, exact_guests, discount_pct::float8, only_night`

func scanOffer(row pgx.Row) (Offer, error) {
	var o Offer
	err := row.Scan(&o.ID, &o.Name, &o.Tag, &o.Description, &o.Conditions, &o.RoomID,
		&o.Image, &o.ImageAlt, &o.MinNights, &o.ExactGuests, &o.DiscountPct, &o.OnlyNight)
	return o, err
}

func (s *Store) Offers(ctx context.Context) ([]Offer, error) {
	rows, err := s.db.Query(ctx, `SELECT `+offerCols+` FROM offers ORDER BY sort`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Offer, error) { return scanOffer(r) })
}

func (s *Store) Offer(ctx context.Context, id string) (Offer, error) {
	o, err := scanOffer(s.db.QueryRow(ctx, `SELECT `+offerCols+` FROM offers WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

// ---------- reservas ----------

type NewReservation struct {
	Room      Room
	OfferID   *string
	Arrival   time.Time
	Departure time.Time
	Guests    int
	Name      string
	Email     string
	Phone     string
	Requests  string
	Quote     Quote
}

// CreateReservation bloquea la fila de la habitación para que dos reservas simultáneas
// no puedan pisarse las fechas.
func (s *Store) CreateReservation(ctx context.Context, in NewReservation) (Reservation, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Reservation{}, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT 1 FROM rooms WHERE id = $1 FOR UPDATE`, in.Room.ID); err != nil {
		return Reservation{}, err
	}
	var clash bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM reservations
		  WHERE room_id = $1 AND status = 'confirmada' AND arrival < $3 AND departure > $2)`,
		in.Room.ID, in.Arrival, in.Departure).Scan(&clash)
	if err != nil {
		return Reservation{}, err
	}
	if clash {
		return Reservation{}, ErrUnavailable
	}

	code := newCode()
	_, err = tx.Exec(ctx, `
		INSERT INTO reservations (code, room_id, offer_id, arrival, departure, guests, name, email, phone,
		                          requests, nights, subtotal, discount, total)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		code, in.Room.ID, in.OfferID, in.Arrival, in.Departure, in.Guests, in.Name, in.Email, in.Phone,
		in.Requests, in.Quote.Nights, in.Quote.Subtotal, in.Quote.Discount, in.Quote.Total)
	if err != nil {
		return Reservation{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Reservation{}, err
	}
	return s.Reservation(ctx, code)
}

const resSelect = `
	SELECT x.code, x.room_id, r.name, x.offer_id, to_char(x.arrival,'YYYY-MM-DD'), to_char(x.departure,'YYYY-MM-DD'),
	       x.guests, x.name, x.email, x.phone, x.requests, x.nights, x.subtotal::float8, x.discount::float8,
	       x.total::float8, x.status, x.created_at
	FROM reservations x JOIN rooms r ON r.id = x.room_id`

func scanRes(row pgx.Row) (Reservation, error) {
	var v Reservation
	err := row.Scan(&v.Code, &v.RoomID, &v.RoomName, &v.OfferID, &v.Arrival, &v.Departure, &v.Guests,
		&v.Name, &v.Email, &v.Phone, &v.Requests, &v.Nights, &v.Subtotal, &v.Discount, &v.Total,
		&v.Status, &v.CreatedAt)
	return v, err
}

func (s *Store) Reservation(ctx context.Context, code string) (Reservation, error) {
	v, err := scanRes(s.db.QueryRow(ctx, resSelect+` WHERE x.code = $1`, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *Store) CancelReservation(ctx context.Context, code string) error {
	tag, err := s.db.Exec(ctx,
		`UPDATE reservations SET status = 'cancelada' WHERE code = $1 AND status = 'confirmada'`, code)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) Reservations(ctx context.Context) ([]Reservation, error) {
	rows, err := s.db.Query(ctx, resSelect+` ORDER BY x.arrival DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Reservation, error) { return scanRes(r) })
}

// ---------- contacto ----------

func (s *Store) CreateContact(ctx context.Context, name, email, msg string) (ContactMessage, error) {
	m := ContactMessage{Name: name, Email: email, Message: msg}
	err := s.db.QueryRow(ctx,
		`INSERT INTO contact_messages (name, email, message) VALUES ($1,$2,$3) RETURNING id, created_at`,
		name, email, msg).Scan(&m.ID, &m.CreatedAt)
	return m, err
}

func (s *Store) ContactMessages(ctx context.Context) ([]ContactMessage, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, name, email, message, created_at FROM contact_messages ORDER BY created_at DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ContactMessage, error) {
		var m ContactMessage
		err := r.Scan(&m.ID, &m.Name, &m.Email, &m.Message, &m.CreatedAt)
		return m, err
	})
}

// newCode genera códigos tipo "BP-7K3QZ9" (sin caracteres ambiguos).
func newCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 6)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return "BP-" + string(b)
}
