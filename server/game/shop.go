package farm

import (
	"encoding/json"
	"time"

	"terreno/farm/server/game/economy"
	"terreno/farm/shared/catalogs"
)

// As sementes de tier 4 usam notas verdes.
const rareSeedTier = 4

type ShopItem struct {
	InventoryOnly bool   `json:"inventoryOnly,omitempty"`
	ID            string `json:"id"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	Currency      string `json:"currency"`
	Price         int    `json:"price"`
	CoinPrice     int    `json:"coinPrice,omitempty"`
	PackSize      int    `json:"packSize,omitempty"`
	Description   string `json:"description"`
	Level         int    `json:"level"`
	SellPrice     int    `json:"sellPrice"`
	GrowSeconds   int    `json:"growSeconds"`
	Reward        int    `json:"reward"`
	XP            int    `json:"xp"`
	Tier          int    `json:"tier,omitempty"`
}

// Custo da oferta inteira, incluindo todas as unidades de um pacote.
func (s ShopItem) costInGold() int {
	if s.Currency == "greenCoins" {
		return economy.NoteValue * s.Price
	}
	return s.Price
}

func (s *ShopItem) setProduction() {
	if s.Category == "sementes" {
		if s.GrowSeconds <= 0 || s.Reward <= 0 || s.XP <= 0 || s.Tier < 1 || s.Tier > rareSeedTier || (s.Tier == rareSeedTier) != (s.Currency == "greenCoins") {
			panic("semente sem regra de cultivo compatível: " + s.ID)
		}
		crops[s.ID] = cropRule{s.Price, s.Reward, s.XP, time.Duration(s.GrowSeconds) * time.Second}
	} else if rule, ok := producers[s.ID]; ok {
		s.GrowSeconds = rule.Seconds
		s.Reward = rule.Coins
		s.XP = rule.XP
	}
}

var shopItems, youngItems []ShopItem
var shopByID = map[string]ShopItem{}

func init() {
	var all []ShopItem
	if err := json.Unmarshal([]byte(catalogs.ItemsJSON()), &all); err != nil {
		panic(err)
	}
	for i := range all {
		item := &all[i]
		_, duplicate := shopByID[item.ID]
		if item.InventoryOnly {
			if duplicate || item.Category != "animais" || item.ID == "" || item.Price != 0 || item.SellPrice != 0 {
				panic("filhote inválido: " + item.ID)
			}
			youngItems = append(youngItems, *item)
			shopByID[item.ID] = *item
			continue
		}
		if item.PackSize != 0 && (item.PackSize < 2 || (item.Category != "sementes" && item.Category != "insumos") || item.Currency != "greenCoins") {
			panic("pacote inválido: " + item.ID)
		}
		if duplicate || item.ID == "" || item.Level < 1 || item.Level > 60 ||
			item.Price < 1 || item.SellPrice < 1 || item.SellPrice > max(1, (item.costInGold()-1)/max(1, item.PackSize)) ||
			(item.Currency != "coins" && item.Currency != "greenCoins") {
			panic("item de loja inválido: " + item.ID)
		}
		item.setProduction()
		shopItems = append(shopItems, *item)
		shopByID[item.ID] = *item
	}
}
