package main

import "time"

// Las estructuras de contenido usan las mismas claves que contenido.json del sitio,
// así el front puede cambiar la URL del fetch sin tocar nada más.

type Social struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Hotel struct {
	Name     string   `json:"name"`
	Location string   `json:"location"`
	Address  string   `json:"address"`
	Hours    string   `json:"hours"`
	Email    string   `json:"email"`
	Phone    string   `json:"phone"`
	Socials  []Social `json:"socials"`
}

type Room struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Detail      string   `json:"detail"`
	Guests      int      `json:"guests"`
	Price       float64  `json:"price"`
	Area        int      `json:"area"`
	Bed         string   `json:"bed"`
	Image       string   `json:"image"`
	ImageAlt    string   `json:"imageAlt"`
	Amenities   []string `json:"amenities"`
}

type Service struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Detail      *string `json:"detail,omitempty"`
	Image       *string `json:"image,omitempty"`
	ImageAlt    *string `json:"imageAlt,omitempty"`
}

type Offer struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Tag         string   `json:"tag"`
	Description string   `json:"description"`
	Conditions  []string `json:"conditions"`
	RoomID      string   `json:"roomId"`
	Image       string   `json:"image"`
	ImageAlt    string   `json:"imageAlt"`

	// Reglas internas (no se exponen).
	MinNights   int     `json:"-"`
	ExactGuests *int    `json:"-"`
	DiscountPct float64 `json:"-"`
	OnlyNight   *int    `json:"-"`
}

type Content struct {
	Hotel    Hotel     `json:"hotel"`
	Rooms    []Room    `json:"rooms"`
	Services []Service `json:"services"`
	Offers   []Offer   `json:"offers"`
}

// Quote es el cálculo de precio de una estancia.
type Quote struct {
	Nights   int     `json:"noches"`
	Subtotal float64 `json:"subtotal"`
	Discount float64 `json:"descuento"`
	Total    float64 `json:"total"`
}

type Reservation struct {
	Code      string  `json:"codigo"`
	RoomID    string  `json:"habitacion"`
	RoomName  string  `json:"habitacionNombre"`
	OfferID   *string `json:"oferta,omitempty"`
	Arrival   string  `json:"entrada"`
	Departure string  `json:"salida"`
	Guests    int     `json:"huespedes"`
	Name      string  `json:"nombre"`
	Email     string  `json:"correo"`
	Phone     string  `json:"telefono"`
	Requests  string  `json:"solicitudes"`
	Quote
	Status    string    `json:"estado"`
	CreatedAt time.Time `json:"creada"`
}

type ContactMessage struct {
	ID        int64     `json:"id"`
	Name      string    `json:"nombre"`
	Email     string    `json:"correo"`
	Message   string    `json:"mensaje"`
	CreatedAt time.Time `json:"creado"`
}
