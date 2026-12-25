// Package fixture generates deterministic synthetic charges. It shares no code
// with package answers, so its totals can serve as an oracle.
package fixture

import (
	"fmt"
	"math/rand/v2"
)

// Charge is one synthetic record. IDs exceed 2^53 on purpose.
type Charge struct {
	ID       int64
	Created  string
	Customer string
	Region   string
	Status   string
	Cents    int64
	Note     string
}

var regions = []string{"us-east", "us-west", "eu-north", "eu-south", "apac", "latam", "mea"}

// Charges returns n base rows preceded by extra newer rows, newest first, like
// a live list endpoint. Row content depends only on its sequence number.
func Charges(n, extra int) []Charge {
	out := make([]Charge, 0, n+extra)
	for seq := n + extra - 1; seq >= 0; seq-- {
		r := rand.New(rand.NewPCG(4039, uint64(seq)))
		status := "paid"
		switch x := r.IntN(100); {
		case x < 7:
			status = "failed"
		case x < 10:
			status = "refunded"
		}
		out = append(out, Charge{
			ID:       9007199254740993 + int64(seq),
			Created:  fmt.Sprintf("2026-%02d-%02dT%02d:%02d:00Z", 1+seq*12/(n+extra+1), 1+r.IntN(28), r.IntN(24), r.IntN(60)),
			Customer: fmt.Sprintf("cus_%05d", r.IntN(n/4+1)),
			Region:   regions[r.IntN(len(regions))],
			Status:   status,
			Cents:    1 + r.Int64N(99999),
			Note:     fmt.Sprintf("order %x", r.Uint32()),
		})
	}
	return out
}

// Amount renders cents the way encoding/json renders the equivalent float.
func (c Charge) Amount() float64 { return float64(c.Cents) / 100 }
