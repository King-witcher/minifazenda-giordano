package farm

import (
	"cmp"
	"slices"
	"time"

	"terreno/apps/backend/src/problem"

	"terreno/farm/server/game/economy"
	"terreno/farm/server/game/fair"
	"terreno/farm/server/game/progression"
)

const slowCrop = 72 * time.Hour

// Construções guardadas no inventário não ajudam a fazenda.
func (f *Farm) hasPiece(kind string) bool {
	return slices.ContainsFunc(f.Objects, func(o WorldObject) bool { return o.Kind == kind })
}

func (f *Farm) orderSlots() int {
	slots := fair.BaseSlots
	for _, kind := range []string{"moinho", "cabana"} {
		if f.hasPiece(kind) {
			slots++
		}
	}
	return slots
}

func (f *Farm) drawOrder() fair.Order {
	level := f.level()
	var crops, products []fair.Product
	for _, item := range shopItems {
		if item.Category == "sementes" && item.Level <= level && item.PackSize == 0 && item.Currency == "coins" {
			crops = append(crops, fair.Product{
				ID: item.ID, Coins: item.Reward * economy.HarvestUnits(false),
				Slow: time.Duration(item.GrowSeconds)*time.Second >= slowCrop,
			})
		}
	}
	slices.SortStableFunc(crops, func(a, b fair.Product) int {
		return cmp.Compare(shopByID[a.ID].Level, shopByID[b.ID].Level)
	})
	for o := range f.herdMembers {
		rule, ok := producers[o.Kind]
		// O frete é um serviço e não vai para a banca da feira.
		if !ok || rule.Product == "frete" {
			continue
		}
		i := slices.IndexFunc(products, func(p fair.Product) bool { return p.ID == rule.Product })
		if i < 0 {
			products = append(products, fair.Product{ID: rule.Product, Coins: rule.Coins, Limit: o.Quantity})
			continue
		}
		products[i].Limit += o.Quantity
		products[i].Coins = max(products[i].Coins, rule.Coins)
	}
	f.Orders.Next++
	order := fair.Draw(f.Orders.Next, f.XP, level, crops, products)
	// Evita dois fregueses pedindo a mesma coisa. O limite de tentativas cobre
	// o começo do jogo, quando há poucas combinações.
	for attempt := 1; attempt < 10 && f.repeatsOrder(order); attempt++ {
		order = fair.Draw(f.Orders.Next, f.XP+attempt<<32, level, crops, products)
	}
	if f.hasPiece("poco") {
		order.Coins += order.Coins / 10
	}
	order.XP = fair.XP(progression.XPToAdvance(min(level, maxLevel-1)))
	return order
}

func (f *Farm) repeatsOrder(order fair.Order) bool {
	return slices.ContainsFunc(f.Orders.Open, func(open fair.Order) bool {
		return slices.EqualFunc(open.Items, order.Items, func(a, b fair.Item) bool { return a.Product == b.Product })
	})
}

// RefreshOrders preenche as vagas da feira. As encomendas da estreia chegam
// na hora. Uma vaga aberta depois espera como qualquer outra, para que guardar
// e recolocar uma construção não renda pedidos imediatos.
func (f *Farm) RefreshOrders(now time.Time) {
	debut := f.Orders.Next == 0
	for len(f.Orders.Open) < f.orderSlots() {
		order := f.drawOrder()
		if !debut {
			at := now.UTC().Add(fair.RefillAfter)
			order.ArrivesAt = &at
		}
		f.Orders.Open = append(f.Orders.Open, order)
	}
}

func (f *Farm) replaceOrder(index int, at time.Time) {
	if len(f.Orders.Open) > f.orderSlots() {
		f.Orders.Open = slices.Delete(f.Orders.Open, index, index+1)
		return
	}
	order := f.drawOrder()
	at = at.UTC()
	order.ArrivesAt = &at
	f.Orders.Open[index] = order
}

func (f *Farm) handleOrder(c Command, now time.Time) error {
	index := slices.IndexFunc(f.Orders.Open, func(o fair.Order) bool { return c.Order != nil && o.ID == *c.Order })
	if index < 0 {
		return problem.New(409, "unknown_order", "Essa encomenda já saiu da feira.")
	}
	order := f.Orders.Open[index]
	if !order.Arrived(now) {
		return problem.New(409, "order_wait", "O próximo freguês ainda não chegou.")
	}
	if c.Type == "skipOrder" {
		f.replaceOrder(index, now.Add(fair.ReplaceAfter))
		return nil
	}
	for _, item := range order.Items {
		if f.Products[item.Product] < item.Quantity {
			return problem.New(409, "missing_products", "Ainda faltam produtos para esta encomenda.")
		}
	}
	for _, item := range order.Items {
		f.Products[item.Product] -= item.Quantity
		if f.Products[item.Product] == 0 {
			delete(f.Products, item.Product)
		}
	}
	f.Coins += order.Coins
	f.AwardXP(order.XP)
	f.Orders.Delivered++
	if f.Orders.Delivered%fair.PrizeEvery == 0 {
		f.GreenCoins += fair.PrizeNotes
	}
	f.replaceOrder(index, now.Add(fair.RefillAfter))
	return nil
}
