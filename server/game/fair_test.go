package farm

import (
	"encoding/json"
	"testing"
	"time"

	"terreno/farm/server/game/fair"
	"terreno/farm/server/game/progression"
)

func fillProducts(f *Farm, o fair.Order) {
	for _, item := range o.Items {
		f.Products[item.Product] = item.Quantity
	}
}

func TestOrderDelivery(t *testing.T) {
	now := time.Now().UTC()
	f := New(now)
	if len(f.Orders.Open) != fair.BaseSlots {
		t.Fatal(f.Orders)
	}
	order := f.Orders.Open[1]
	cmd := Command{Type: "deliverOrder", Order: &order.ID}
	requireRejection(t, &f, cmd, now, "missing_products")
	fillProducts(&f, order)
	f.Products[order.Items[0].Product]++
	coins, notes := f.Coins, f.GreenCoins
	if err := f.Apply(cmd, now); err != nil {
		t.Fatal(err)
	}
	if f.Coins != coins+order.Coins || f.XP != order.XP || f.Orders.Delivered != 1 || f.GreenCoins != notes {
		t.Fatal(f.Coins, f.XP, f.Orders)
	}
	if len(f.Products) != 1 || f.Products[order.Items[0].Product] != 1 {
		t.Fatal(f.Products)
	}
	requireRejection(t, &f, cmd, now, "unknown_order")
	next := f.Orders.Open[1]
	if next.ArrivesAt == nil || !next.ArrivesAt.Equal(now.Add(fair.RefillAfter)) {
		t.Fatal(next)
	}
	fillProducts(&f, next)
	for _, kind := range []string{"deliverOrder", "skipOrder"} {
		requireRejection(t, &f, Command{Type: kind, Order: &next.ID}, next.ArrivesAt.Add(-1), "order_wait")
	}
	if err := f.Apply(Command{Type: "deliverOrder", Order: &next.ID}, *next.ArrivesAt); err != nil {
		t.Fatal(err)
	}
	requireRejection(t, &f, Command{Type: "deliverOrder"}, now, "unknown_order")
}

func TestSkippedOrderPaysNothing(t *testing.T) {
	now := time.Now().UTC()
	f := New(now)
	id := f.Orders.Open[0].ID
	if err := f.Apply(Command{Type: "skipOrder", Order: &id}, now); err != nil {
		t.Fatal(err)
	}
	next := f.Orders.Open[0]
	if f.Coins != 40 || f.XP != 0 || f.Orders.Delivered != 0 || next.ID == id || !next.ArrivesAt.Equal(now.Add(fair.ReplaceAfter)) {
		t.Fatal(f.Orders)
	}
}

func TestEveryTenthDeliveryPaysNotes(t *testing.T) {
	now := time.Now().UTC()
	f := New(now)
	f.XP = levelRewards[maxLevel-1].XPRequired
	notes := f.GreenCoins
	for n := 1; n <= 2*fair.PrizeEvery; n++ {
		order := f.Orders.Open[0]
		if order.ArrivesAt != nil {
			now = *order.ArrivesAt
		}
		fillProducts(&f, order)
		if err := f.Apply(Command{Type: "deliverOrder", Order: &order.ID}, now); err != nil {
			t.Fatal(err)
		}
		if f.GreenCoins != notes+n/fair.PrizeEvery*fair.PrizeNotes {
			t.Fatal(n, f.GreenCoins)
		}
	}
}

// Guardar e recolocar uma construção não pode render encomendas imediatas.
func TestBuildingsOpenOrderSlots(t *testing.T) {
	now := time.Now().UTC()
	f := New(now)
	for i, kind := range []string{"moinho", "cabana"} {
		f.Inventory[kind] = 1
		if err := f.Apply(Command{Type: "place", Item: kind}, now); err != nil {
			t.Fatal(err)
		}
		if n := len(f.Orders.Open); n != fair.BaseSlots+i+1 || f.Orders.Open[n-1].Arrived(now) {
			t.Fatal(kind, f.Orders)
		}
	}
	if err := f.Apply(Command{Type: "removeObject", Object: "item-moinho"}, now); err != nil || len(f.Orders.Open) != 5 {
		t.Fatal(err, f.Orders)
	}
	id := f.Orders.Open[0].ID
	if err := f.Apply(Command{Type: "skipOrder", Order: &id}, now); err != nil || len(f.Orders.Open) != 4 {
		t.Fatal(err, f.Orders)
	}
}

func TestOrdersAskForWhatTheFarmHas(t *testing.T) {
	now := time.Now().UTC()
	for level := 1; level <= maxLevel; level++ {
		f := New(now)
		f.XP = levelRewards[level-1].XPRequired
		for range 40 {
			order := f.drawOrder()
			if len(order.Items) < 1 || len(order.Items) > 2 || order.Coins < 1 ||
				order.XP != fair.XP(progression.XPToAdvance(min(level, maxLevel-1))) {
				t.Fatal(order)
			}
			for _, item := range order.Items {
				if crop, ok := shopByID[item.Product]; ok && crop.Category == "sementes" {
					if crop.Level > level || crop.PackSize > 0 || crop.Currency != "coins" || item.Quantity > 2*(2+level/10) {
						t.Fatal(level, item)
					}
				} else if (item.Product != "maca" && item.Product != "manga" && item.Product != "coco") || item.Quantity != 1 {
					t.Fatal("pedido de produto que a fazenda não tem", item)
				}
			}
		}
	}
}

// Uma conta anterior à feira recebe as mesmas encomendas na leitura e na gravação.
func TestOrdersAreStableBeforeTheFirstSave(t *testing.T) {
	now := time.Now().UTC()
	f := New(now)
	f.Orders = fair.Board{}
	other := f
	f.RefreshStages(now)
	if err := other.Apply(Command{Type: "harvest", Plot: address(0)}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	first, _ := json.Marshal(f.Orders)
	second, _ := json.Marshal(other.Orders)
	if string(first) != string(second) {
		t.Fatal(string(first), string(second))
	}
}

func TestOnlyRipeCropsFillBaskets(t *testing.T) {
	now := time.Now().UTC()
	f := New(now)
	if err := f.Apply(Command{Type: "harvest", Plot: address(0)}, now); err != nil || f.Products["mirtilo"] != 1 {
		t.Fatal(err, f.Products)
	}
	f.Plots[2].sow("cenoura", now)
	early := now.Add(crops["cenoura"].growsIn * 4 / 5)
	if err := f.Apply(Command{Type: "earlyHarvest", Plot: address(2), Crop: "cenoura"}, early); err != nil || f.Products["cenoura"] != 0 {
		t.Fatal(err, f.Products)
	}
}

func TestRepeatedPiecesOccupyTheirOwnSpace(t *testing.T) {
	now := time.Now().UTC()
	for _, kind := range []string{"celeiro", "estabulo", "cerca", "moinho"} {
		f := New(now)
		f.XP = levelRewards[maxLevel-1].XPRequired
		f.Coins = 2 * shopByID[kind].Price
		f.Plots = f.Plots[:0]
		for range 2 {
			if err := f.Apply(Command{Type: "buy", Item: kind}, now); err != nil {
				t.Fatal(kind, err)
			}
		}
		pieces := map[string]bool{}
		capacity := 0
		for _, o := range f.Objects[5:] {
			if o.Kind != kind || o.Quantity != 1 {
				t.Fatal(o)
			}
			pieces[o.ID] = true
			capacity += o.capacity()
		}
		if len(pieces) != 2 || f.Coins != 0 || f.Inventory[kind] != 2 {
			t.Fatal(kind, pieces, f.Inventory)
		}
		if shelter := kind == "celeiro" || kind == "estabulo"; shelter && capacity != 36 {
			t.Fatal(kind, capacity)
		}
		if err := f.Apply(Command{Type: "sell", Item: kind}, now); err != nil || len(f.Objects) != 6 || f.Inventory[kind] != 1 {
			t.Fatal(kind, err, len(f.Objects))
		}
	}
}

func TestDebutOrdersArriveTogetherAndDiffer(t *testing.T) {
	now := time.Now().UTC()
	for level := 1; level <= maxLevel; level++ {
		f := New(now)
		f.XP = levelRewards[level-1].XPRequired
		f.Objects = append(f.Objects, WorldObject{ID: "item-moinho", Kind: "moinho", Col: 3, Row: 3, Quantity: 1})
		f.Orders = fair.Board{}
		f.RefreshOrders(now)
		if len(f.Orders.Open) != fair.BaseSlots+1 {
			t.Fatal(f.Orders)
		}
		seen := map[string]bool{}
		for _, order := range f.Orders.Open {
			key := ""
			for _, item := range order.Items {
				key += item.Product + " "
			}
			if order.ArrivesAt != nil || seen[key] {
				t.Fatal(level, f.Orders.Open)
			}
			seen[key] = true
		}
	}
}
