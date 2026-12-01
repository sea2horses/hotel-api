package main

import (
	"errors"
	"fmt"
	"math"
)

// quote calcula noches, subtotal, descuento y total. Si offer != nil valida que aplique.
func quote(room Room, guests, nights int, offer *Offer) (Quote, error) {
	q := Quote{Nights: nights, Subtotal: round2(room.Price * float64(nights))}

	if offer != nil {
		switch {
		case offer.RoomID != room.ID:
			return q, errors.New("la promoción no aplica a esta habitación")
		case nights < offer.MinNights:
			return q, fmt.Errorf("la promoción requiere mínimo %d noches", offer.MinNights)
		case offer.ExactGuests != nil && guests != *offer.ExactGuests:
			return q, fmt.Errorf("la promoción es para %d huéspedes", *offer.ExactGuests)
		}
		if offer.OnlyNight != nil {
			q.Discount = room.Price * offer.DiscountPct / 100 // solo esa noche
		} else {
			q.Discount = q.Subtotal * offer.DiscountPct / 100
		}
		q.Discount = round2(q.Discount)
	}

	q.Total = round2(q.Subtotal - q.Discount)
	return q, nil
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }
