package platform

import (
	"testing"

	farm "terreno/farm/server/game"
)

func address[T any](v T) *T { return &v }

func objectByID(t *testing.T, f farm.Farm, id string) farm.WorldObject {
	t.Helper()
	for _, o := range f.Objects {
		if o.ID == id {
			return o
		}
	}
	t.Fatalf("objeto ausente: %s", id)
	return farm.WorldObject{}
}

func testShopItem(id string) farm.ShopItem {
	for _, item := range farm.ShopCatalog().Items {
		if item.ID == id {
			return item
		}
	}
	panic("oferta ausente na loja de teste: " + id)
}

func xpRequired(level int) int {
	return farm.ShopCatalog().Rewards[level-1].XPRequired
}

var testInitialBounds = farm.Bounds{MinCol: -2, MaxCol: 5, MinRow: -2, MaxRow: 5}

// Valores fixados pelas migrações 19 e 20. Eles não acompanham o catálogo atual.
// Sem horas, a migração conserva o prazo que o produtor já tinha.
var legacyCycles = map[string]struct{ hours, coins int }{
	"macieira": {0, 80}, "bananeira": {0, 88}, "mangueira": {0, 144}, "coqueiro": {0, 208},
	"cerejeira": {0, 165}, "cajueiro": {0, 290}, "cajazeira": {0, 379}, "goiabeira": {0, 266},
	"galinha": {24, 18}, "galinha-branca": {8, 10}, "porco": {12, 23}, "vaca": {24, 64},
	"nelore": {16, 48}, "holandesa": {12, 40}, "carneiro": {24, 54}, "cavalo": {18, 66}, "egua": {16, 64},
}

func checkPrizesIntegration(t *testing.T, f farm.Farm, levels ...int) {
	t.Helper()
	if len(f.LevelPrizes) != len(levels) {
		t.Fatal(f.LevelPrizes, levels)
	}
	earned := map[string]int{}
	for i, p := range f.LevelPrizes {
		if p.Level != levels[i] || p.Tier < 1 || p.Tier > 3 {
			t.Fatal(p, levels[i])
		}
		found := false
		reward := farm.ShopCatalog().Rewards[p.Level-1]
		for _, item := range farm.ShopCatalog().RewardTiers[p.Tier-1].Items {
			scale := reward.ItemScale
			if testShopItem(item.Item).Category == "sementes" {
				scale = reward.SeedScale
			}
			if item.Item == p.Item && item.Quantity*scale == p.Quantity {
				found = true
				break
			}
		}
		if !found {
			t.Fatal("presente fora da faixa", p)
		}
		earned[p.Item] += p.Quantity
	}
	for id, total := range earned {
		if f.Inventory[id] != total {
			t.Fatal(id, total, f.Inventory)
		}
	}
}
