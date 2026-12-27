// Package fair monta as encomendas da feira.
package fair

import (
	"math/rand/v2"
	"time"
)

const (
	BaseSlots     = 3
	PrizeEvery    = 10
	PrizeNotes    = 5
	RefillAfter   = 4 * time.Hour
	ReplaceAfter  = 2 * time.Hour
	recentCrops   = 8
	minimumXP     = 8
	levelFraction = 20
)

type Item struct {
	Product  string `json:"product"`
	Quantity int    `json:"quantity"`
}

// Uma encomenda com ArrivesAt no futuro ocupa a vaga, mas ainda não pode ser atendida.
type Order struct {
	ID        int        `json:"id"`
	Items     []Item     `json:"items"`
	Coins     int        `json:"coins"`
	XP        int        `json:"xp"`
	ArrivesAt *time.Time `json:"arrivesAt,omitempty"`
}

func (o Order) Arrived(now time.Time) bool {
	return o.ArrivesAt == nil || !now.Before(*o.ArrivesAt)
}

type Board struct {
	Open      []Order `json:"open"`
	Delivered int     `json:"delivered"`
	Next      int     `json:"next"`
}

// Product descreve o que a fazenda consegue entregar. Limit vale para árvores
// e animais, que rendem uma unidade por exemplar.
type Product struct {
	ID    string
	Coins int
	Slow  bool
	Limit int
}

// XP entrega uma fração do nível atual, para que fazendas pequenas também avancem.
func XP(levelCost int) int { return max(minimumXP, levelCost/levelFraction) }

// Draw é determinístico para que a leitura e a gravação da mesma fazenda
// mostrem o mesmo pedido. crops vem ordenado do desbloqueio mais antigo ao mais novo.
func Draw(id, seed, level int, crops, producers []Product) Order {
	roll := rand.New(rand.NewPCG(uint64(id), uint64(seed)))
	recent := crops[max(0, len(crops)-recentCrops):]
	first := recent[roll.IntN(len(recent))]
	order := Order{ID: id}
	add := func(p Product) {
		base := 2 + level/10
		if p.Slow {
			base = max(1, base/2)
		}
		quantity := base + roll.IntN(base+1)
		if p.Limit > 0 {
			quantity = 1 + roll.IntN(min(p.Limit, base))
		}
		order.Items = append(order.Items, Item{p.ID, quantity})
		order.Coins += quantity * p.Coins
	}
	add(first)
	if roll.IntN(5) < 2 {
		var others []Product
		for _, p := range append(append([]Product{}, recent...), producers...) {
			if p.ID != first.ID {
				others = append(others, p)
			}
		}
		if len(others) > 0 {
			add(others[roll.IntN(len(others))])
		}
	}
	return order
}
