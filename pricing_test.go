package main

import "testing"

func TestQuote(t *testing.T) {
	jardin := Room{ID: "jardin", Price: 125}
	terraza := Room{ID: "suite-terraza", Price: 175}
	two, three := 2, 3
	escapada := &Offer{RoomID: "suite-terraza", MinNights: 2, ExactGuests: &two, DiscountPct: 10}
	tresNoches := &Offer{RoomID: "jardin", MinNights: 3, DiscountPct: 20, OnlyNight: &three}

	cases := []struct {
		name    string
		room    Room
		guests  int
		nights  int
		offer   *Offer
		total   float64
		wantErr bool
	}{
		{"sin oferta", jardin, 2, 2, nil, 250, false},
		{"escapada ok", terraza, 2, 2, escapada, 315, false}, // 350 - 10 %
		{"escapada 3 huéspedes", terraza, 3, 2, escapada, 0, true},
		{"escapada 1 noche", terraza, 2, 1, escapada, 0, true},
		{"escapada otra habitación", jardin, 2, 2, escapada, 0, true},
		{"tercera noche", jardin, 2, 3, tresNoches, 350, false},           // 375 - 25
		{"tercera noche, 4 noches", jardin, 2, 4, tresNoches, 475, false}, // 500 - 25
		{"tercera noche, 2 noches", jardin, 2, 2, tresNoches, 0, true},
	}
	for _, c := range cases {
		q, err := quote(c.room, c.guests, c.nights, c.offer)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.name, err, c.wantErr)
			continue
		}
		if !c.wantErr && q.Total != c.total {
			t.Errorf("%s: total=%v, want %v", c.name, q.Total, c.total)
		}
	}
}
