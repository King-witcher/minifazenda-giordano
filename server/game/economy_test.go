package farm

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestEconomiaConsistenciaCatalogo(t *testing.T) {
	shop := ShopCatalog()
	if len(shop.Items)+len(shop.YoungItems) != len(shopByID) || len(shop.Items) != 85 || len(shop.YoungItems) != 5 || len(shop.Rewards) != 100 || len(shop.RewardTiers) != 3 {
		t.Fatal(len(shop.Items), len(shop.Rewards), len(shop.RewardTiers))
	}
	for i, reward := range shop.Rewards {
		var sum float64
		for _, chance := range reward.TierChances {
			if chance < 0 || chance > 100 {
				t.Fatal("probabilidade inválida", reward)
			}
			sum += chance
		}
		if reward.Level != i+1 || reward.GreenCoins < 1 || math.Abs(sum-100) > 1e-8 {
			t.Fatal("presente inválido", reward)
		}
	}
	for i, tier := range shop.RewardTiers {
		if tier.Tier != i+1 || len(tier.Items) == 0 {
			t.Fatal("faixa de presentes inválida", tier)
		}
		for _, gift := range tier.Items {
			if gift.Item == "gasolina" || shopByID[gift.Item].ID == "" || gift.Quantity < 1 {
				t.Fatal("presente indisponível", gift)
			}
		}
	}
	var unlocked []string
	for _, item := range shop.Items {
		if item != shopByID[item.ID] || item.Level < 1 || item.Level > 60 || item.SellPrice < 1 || item.SellPrice >= item.costInGold() {
			t.Fatal("preço ou nível incoerente", item)
		}
		if item.Category == "sementes" && item.Level == 1 {
			unlocked = append(unlocked, item.ID)
		}
		if item.Category == "animais" || item.Category == "arvores" {
			switch item.ID {
			case "boi":
				if item.GrowSeconds != 0 || item.Reward != 0 || item.XP != 0 {
					t.Fatal("animal sem coleta com rendimento", item)
				}
				continue
			}
			rule := producers[item.ID]
			if item.GrowSeconds <= 0 || item.GrowSeconds != rule.Seconds || item.Reward != rule.Coins || item.XP != rule.XP {
				t.Fatal("produção não corresponde à loja", item)
			}
		}
	}
	slices.Sort(unlocked)
	if !slices.Equal(unlocked, []string{"cenoura", "mirtilo"}) {
		t.Fatal("sementes do nível inicial", unlocked)
	}
	catalog := CropCatalog(time.Time{})
	if len(catalog.Crops) != len(crops) || len(catalog.Crops) != 40 {
		t.Fatal("culturas ausentes", len(catalog.Crops))
	}
	for _, seed := range catalog.Crops {
		item := shopByID[seed.ID]
		if item.Category != "sementes" || item.Tier != seed.Tier || item.Level != seed.Level || item.Price != seed.Cost || item.Currency != seed.Currency ||
			item.GrowSeconds != seed.GrowSeconds || item.Reward != seed.Reward || seed.XP != item.XP || seed.XP != crops[seed.ID].xp {
			t.Fatal("oferta divergente", item, seed)
		}
		if seed.GrowSeconds < 20*60 || seed.GrowSeconds > 168*3600 {
			t.Fatal(seed)
		}
	}
}

func TestMoedasEFrutas(t *testing.T) {
	now := time.Now().UTC()
	for id, price := range map[string]int{"uva": 150, "lichia": 1450, "carambola": 2950} {
		f := New(now)
		f.Inventory[id] = 1
		f.XP = levelRewards[shopByID[id].Level-1].XPRequired
		f.GreenCoins, f.Coins = 0, price
		for i := 2; i <= 3; i++ {
			if err := f.Apply(Command{Type: "plant", Crop: id, Plot: address(i)}, now); err != nil || f.Coins != price*(3-i) {
				t.Fatal("usar estoque antes das moedas", id, f.Coins, err)
			}
		}
	}
}

func TestEconomiaMaturacaoLonga(t *testing.T) {
	now := time.Now().UTC()
	for id, duration := range map[string]time.Duration{"tulipa": 48 * time.Hour, "abobora-gigante": 96 * time.Hour, "mutante": 72 * time.Hour} {
		p := Plot{}
		p.sow(id, now)
		ready := now.Add(duration)
		rot := ready.Add(duration)
		if p.stageAt(ready.Add(-time.Nanosecond)) != "early" || p.stageAt(ready) != "ready" ||
			p.stageAt(rot.Add(-time.Nanosecond)) != "ready" || p.stageAt(rot) != "rotten" {
			t.Fatal(id, p)
		}
	}
}

func TestBuildingPurchases(t *testing.T) {
	now := time.Now().UTC()
	for _, item := range ShopCatalog().Items {
		if item.Category != "construcoes" {
			continue
		}
		t.Run(item.ID, func(t *testing.T) {
			if item.Currency != "coins" || item.Price < 2500 || item.Price > 120000 {
				t.Fatal("preço de construção fora da faixa", item)
			}
			f := New(now)
			f.XP = levelRewards[item.Level-1].XPRequired
			cmd := Command{Type: "buy", Item: item.ID}
			f.Coins = item.Price - 1
			requireRejection(t, &f, cmd, now, "insufficient_funds")
			f.Coins = item.Price
			owned := f.Inventory[item.ID]
			if err := f.Apply(cmd, now); err != nil || f.Coins != 0 || f.Inventory[item.ID] != owned+1 {
				t.Fatal("compra com saldo exato", err, f.Coins, f.Inventory[item.ID])
			}
		})
	}
}

func TestYoungAnimalsAreNotForSale(t *testing.T) {
	now := time.Now().UTC()
	f := New(now)
	f.XP = levelRewards[maxLevel-1].XPRequired
	f.Coins = 1000
	for _, item := range ShopCatalog().YoungItems {
		f.Inventory[item.ID] = 1
		for _, action := range []string{"buy", "sell"} {
			if err := f.Apply(Command{Type: action, Item: item.ID}, now); err == nil || f.Inventory[item.ID] != 1 || f.Coins != 1000 {
				t.Fatal(action, item.ID, err)
			}
		}
	}
}

func TestFirstBlueberryAndProducerIncome(t *testing.T) {
	now := time.Now().UTC()
	f := New(now)
	if ShopCatalog().Items[0].ID != "mirtilo" || CropCatalog(now).Crops[0].ID != "mirtilo" || f.Plots[0].Crop == nil || *f.Plots[0].Crop != "mirtilo" || f.Plots[0].stageAt(now) != "ready" {
		t.Fatal("mirtilo inicial ausente")
	}
	if err := f.Apply(Command{Type: "harvest", Plot: address(0)}, now); err != nil || f.Coins != 40+10*crops["mirtilo"].reward || f.XP != 1 {
		t.Fatal(err, f.Coins, f.XP)
	}
}
