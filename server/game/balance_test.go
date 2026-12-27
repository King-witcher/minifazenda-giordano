package farm

import (
	"math"
	"testing"
	"time"

	"terreno/farm/server/game/economy"
	"terreno/farm/server/game/progression"
	"terreno/farm/server/game/terrain"
)

// A curva que orienta preços e recompensas. Cada nível melhora o ouro do
// canteiro em 5% e o XP em 4% sobre o valor inicial. Ciclos curtos rendem mais
// por dia porque pedem mais visitas.
func dailyGold(level int) float64 { return 900 * (1 + 0.05*float64(level-1)) }
func dailyXP(level int) float64   { return 8 * (1 + 0.04*float64(level-1)) }
func cyclePace(seconds int) float64 {
	return min(1.5, max(0.8, math.Pow(86400/float64(seconds), 0.10)))
}

func cropDay(item ShopItem) (gold, xp float64) {
	perDay := 86400 / float64(item.GrowSeconds)
	cost := float64(item.costInGold()) / float64(max(1, item.PackSize))
	return (float64(item.Reward*economy.HarvestUnits(false)) - cost) * perDay, float64(item.XP) * perDay
}

func TestCropsFollowTheCurve(t *testing.T) {
	for _, item := range shopItems {
		if item.Category != "sementes" {
			continue
		}
		gold, xp := cropDay(item)
		pace := cyclePace(item.GrowSeconds)
		goldTarget, xpTarget := dailyGold(item.Level)*pace, dailyXP(item.Level)*pace
		if item.Tier == rareSeedTier {
			goldTarget, xpTarget = goldTarget*1.6, xpTarget*1.3
		}
		// O foco da cultura desloca até 12%. Meio ponto cobre o arredondamento inteiro.
		perDay := 86400 / float64(item.GrowSeconds)
		if slack := 0.125*goldTarget + 6*perDay; math.Abs(gold-goldTarget) > slack {
			t.Errorf("%s rende %.0f moedas por dia, alvo %.0f", item.ID, gold, goldTarget)
		}
		if slack := 0.125*xpTarget + perDay/2; math.Abs(xp-xpTarget) > slack && item.XP > 1 {
			t.Errorf("%s rende %.1f XP por dia, alvo %.1f", item.ID, xp, xpTarget)
		}
		if item.Currency == "coins" {
			share := float64(item.Price) / float64(item.Reward*economy.HarvestUnits(false))
			if share < 0.08 || share > 0.26 {
				t.Errorf("%s custa %.0f%% da colheita", item.ID, 100*share)
			}
		}
	}
}

// Um desbloqueio sempre oferece algo que as culturas anteriores não têm.
func TestNoCropIsBornObsolete(t *testing.T) {
	for _, item := range shopItems {
		for _, other := range shopItems {
			if item.Category != "sementes" || other.Category != "sementes" || item.ID == other.ID ||
				item.Tier == rareSeedTier || other.Tier == rareSeedTier || other.Level > item.Level {
				continue
			}
			gold, xp := cropDay(item)
			otherGold, otherXP := cropDay(other)
			if otherGold >= gold && otherXP >= xp && other.GrowSeconds >= item.GrowSeconds {
				t.Errorf("%s já nasce pior que %s", item.ID, other.ID)
			}
		}
	}
}

func TestProducersPayBack(t *testing.T) {
	for _, item := range shopItems {
		rule, ok := producers[item.ID]
		if !ok {
			continue
		}
		daily := float64(rule.Coins) * 86400 / float64(rule.Seconds)
		if days := float64(item.Price) / daily; days < 8 || days > 11 {
			t.Errorf("%s se paga em %.1f dias", item.ID, days)
		}
		// Quatro árvores no quadrado dispensam replantio e rendem pouco mais da metade de um canteiro.
		if share := 4 * daily / dailyGold(item.Level); item.Category == "arvores" && (share < 0.5 || share > 0.6) {
			t.Errorf("%s rende %.0f%% de um canteiro do mesmo nível", item.ID, 100*share)
		}
	}
}

func TestResaleIsAFixedShare(t *testing.T) {
	for _, item := range shopItems {
		share := 0.25
		if item.Category == "maquinas" {
			share = 0.5
		}
		units := max(1, item.PackSize)
		want := float64(item.costInGold()) * share / float64(units)
		if item.CoinPrice > 0 {
			want = float64(item.CoinPrice) * share / float64(units)
		}
		if math.Abs(float64(item.SellPrice)-want) > 0.1*want+0.5 {
			t.Errorf("%s revende por %d, esperado %.0f", item.ID, item.SellPrice, want)
		}
	}
}

func TestMachinesHaveFuelWhenUnlocked(t *testing.T) {
	for _, item := range shopItems {
		if item.Category == "maquinas" && item.Level < shopByID["gasolina"].Level {
			t.Errorf("%s abre antes da gasolina", item.ID)
		}
	}
}

func TestGiftTiersKeepTheirOrder(t *testing.T) {
	for _, reward := range levelRewards {
		previous := 0
		for _, tier := range rewardTiers {
			low, high := math.MaxInt, 0
			for _, entry := range tier.Items {
				item := shopByID[entry.Item]
				value := reward.scaled(entry).Quantity * item.costInGold() / max(1, item.PackSize)
				low, high = min(low, value), max(high, value)
			}
			if low <= previous {
				t.Errorf("nível %d, faixa %d: presente de %d não supera %d", reward.Level, tier.Tier, low, previous)
			}
			previous = high
		}
	}
}

func TestExpansionPriceGrows(t *testing.T) {
	for _, tc := range []struct{ cells, expansions, coins, notes int }{
		{16, 0, 16000, 11}, {20, 1, 40000, 27}, {20, 2, 60000, 40}, {64, 24, 1600000, 1067},
	} {
		if coins, notes := terrain.ExpansionPrice(tc.cells, tc.expansions); coins != tc.coins || notes != tc.notes {
			t.Error(tc, coins, notes)
		}
	}
}

func TestBrazilianCropUnlocks(t *testing.T) {
	now := time.Now().UTC()
	for _, id := range []string{"couve", "quiabo", "batata-doce", "mandioca", "maxixe", "chuchu", "jilo", "pimenta-malagueta", "inhame", "taioba"} {
		t.Run(id, func(t *testing.T) {
			item := shopByID[id]
			f := New(now)
			clear(f.Inventory)
			f.Coins = item.Price
			f.XP = levelRewards[item.Level-1].XPRequired - 1
			plant := Command{Type: "plant", Crop: id, Plot: address(2)}
			requireRejection(t, &f, plant, now, "level_locked")
			f.XP++
			xp := f.XP
			if err := f.Apply(plant, now); err != nil || f.Coins != 0 {
				t.Fatal(err, f.Coins)
			}
			ready := now.Add(time.Duration(item.GrowSeconds) * time.Second)
			if err := f.Apply(Command{Type: "harvest", Plot: address(2)}, ready); err != nil || f.Coins != 10*item.Reward || f.XP != xp+item.XP {
				t.Fatal(err, f.Coins, f.XP)
			}
		})
	}
}

func TestSupplyPayments(t *testing.T) {
	now := time.Now().UTC()
	fuel, bag := shopByID["gasolina"], shopByID["adubo"]
	f := New(now)
	f.XP = levelRewards[fuel.Level-1].XPRequired
	f.Coins, f.GreenCoins = fuel.CoinPrice-1, bag.Price-1
	drum := Command{Type: "buy", Item: "gasolina", Currency: "coins", ExpectedPrice: fuel.CoinPrice}
	requireRejection(t, &f, drum, now, "insufficient_funds")
	f.Coins++
	if err := f.Apply(drum, now); err != nil || f.Coins != 0 || f.Inventory["gasolina"] != 8 {
		t.Fatal(err, f.Coins, f.Inventory)
	}
	drum.ExpectedPrice--
	requireRejection(t, &f, drum, now, "price_changed")
	requireRejection(t, &f, Command{Type: "buy", Item: "adubo", Currency: "coins"}, now, "invalid_currency")
	requireRejection(t, &f, Command{Type: "buy", Item: "adubo"}, now, "insufficient_funds")
	f.GreenCoins = bag.Price + fuel.Price
	for _, id := range []string{"adubo", "gasolina"} {
		if err := f.Apply(Command{Type: "buy", Item: id}, now); err != nil {
			t.Fatal(id, err)
		}
	}
	if f.GreenCoins != 0 || f.Inventory["adubo"] != 1 || f.Inventory["gasolina"] != 16 {
		t.Fatal(f.GreenCoins, f.Inventory)
	}
	// A oficina aumenta o rendimento do tambor sem mudar o preço.
	f.Inventory["oficina"], f.GreenCoins = 1, fuel.Price
	for _, c := range []Command{{Type: "place", Item: "oficina"}, {Type: "buy", Item: "gasolina"}} {
		if err := f.Apply(c, now); err != nil {
			t.Fatal(c, err)
		}
	}
	if f.Inventory["gasolina"] != 28 {
		t.Fatal(f.Inventory)
	}
}

func TestHelpLimit(t *testing.T) {
	now := time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC)
	f := New(now)
	if f.Help.Limit != minimumHelpXP || f.Help.Day != "2026-12-27" {
		t.Fatal(f.Help)
	}
	// O limite do dia não cresce quando a ajuda sobe o nível do visitante.
	if got := f.AwardHelp(30, now); got != 30 || f.XP != 30 {
		t.Fatal(got, f.XP)
	}
	if got := f.AwardHelp(90000, now); got != 10 || f.XP != 40 {
		t.Fatal(got, f.XP)
	}
	if got := f.AwardHelp(5, now.Add(11*time.Hour)); got != 0 {
		t.Fatal("o dia virou antes da meia-noite de Brasília", got)
	}
	if got := f.AwardHelp(5, now.Add(12*time.Hour)); got != 5 || f.Help.Day != "2026-12-28" {
		t.Fatal(got, f.Help)
	}
	f.XP = levelRewards[49].XPRequired
	f.RefreshHelp(now.Add(48 * time.Hour))
	if f.Help.Limit != progression.XPToAdvance(50)/2 || f.Help.XP != 0 {
		t.Fatal(f.Help)
	}
	// A primeira ação do dia já fixa o limite, mesmo na própria fazenda.
	at := now.Add(96 * time.Hour)
	limit := f.Help.Limit
	if err := f.Apply(Command{Type: "till", Col: address(0), Row: address(3)}, at); err != nil {
		t.Fatal(err)
	}
	f.AwardXP(levelRewards[59].XPRequired - f.XP)
	if f.AwardHelp(90000, at) != limit {
		t.Fatal("subir de nível aumentou o limite do dia", f.Help)
	}
}
