package platform

import (
	"context"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"terreno/apps/backend/src/controllers"
	"terreno/apps/backend/src/services"
	farm "terreno/farm/server/game"
	"terreno/farm/server/game/fair"
)

func TestFairUpgrade(t *testing.T) {
	dsn := isolatedTestDSN(t)
	now := time.Now().UTC()
	old, err := controllers.OpenStore(dsn, migrations()[:23], func(ctx context.Context, tx pgx.Tx, id string, now time.Time) error {
		f := farm.New(now)
		f.XP = xpRequired(15)
		f.Inventory = map[string]int{"celeiro": 2, "cerca": 3, "galinha": 1}
		f.Objects = append(f.Objects,
			farm.WorldObject{ID: "item-celeiro", Kind: "celeiro", Col: 4, Row: 4, Wide: true, Blocking: true, Quantity: 2},
			farm.WorldObject{ID: "item-cerca", Kind: "cerca", Col: 0, Row: 4, Blocking: true, Quantity: 3},
			farm.WorldObject{ID: "item-galinha", Kind: "galinha", Col: 0, Row: 5, Slot: 4, Quantity: 1},
		)
		return insertBeforeFair(ctx, tx, id, f)
	})
	if err != nil {
		t.Fatal(err)
	}
	u, token, err := old.Register("Ana", "feira@example.test", "senha-segura", now)
	old.DB.Close()
	if err != nil {
		t.Fatal(err)
	}
	s, err := openStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer s.DB.Close()
	var valid, untouched bool
	if err := s.DB.QueryRow(t.Context(), `SELECT valid_farm_layout(plots,objects,min_col,max_col,min_row,max_row),
		orders='{}'::jsonb AND help='{}'::jsonb FROM farms WHERE user_id=$1`, u.ID).Scan(&valid, &untouched); err != nil || !valid || !untouched {
		t.Fatal(valid, untouched, err)
	}
	key := services.Digest([]byte(token))
	first, _, err := s.Farm(key, nil, now)
	if err != nil || len(first.Orders.Open) != fair.BaseSlots || first.Help.Limit <= 0 || first.Help.XP != 0 || first.Version != 1 {
		t.Fatal(first.Orders, first.Help, err)
	}
	for _, id := range []string{"item-celeiro", "item-cerca"} {
		if objectByID(t, first, id).Quantity != 1 {
			t.Fatal("peça ainda empilhada", first.Objects)
		}
	}
	if first.Inventory["celeiro"] != 2 || first.Inventory["cerca"] != 3 {
		t.Fatal(first.Inventory)
	}
	// O primeiro comando grava as mesmas encomendas que a leitura já mostrou.
	if _, _, err := s.Farm(key, &farm.Command{ID: "colher", Type: "harvest", Plot: address(0)}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	saved, err := s.FarmByUserID(u.ID)
	if err != nil || !reflect.DeepEqual(saved.Orders, first.Orders) {
		t.Fatal(saved.Orders, first.Orders, err)
	}
	place := farm.Command{ID: "segundo", Type: "place", Item: "celeiro"}
	f, _, err := s.Farm(key, &place, now)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(f.Objects, func(o farm.WorldObject) bool { return o.Kind == "celeiro" && o.ID != "item-celeiro" })
	if i < 0 || f.Objects[i].Quantity != 1 || f.Inventory["celeiro"] != 2 {
		t.Fatal(f.Objects, f.Inventory)
	}
	house := farm.Command{ID: "alojar", Type: "move", Object: "item-galinha", ShelterID: f.Objects[i].ID}
	if f, _, err = s.Farm(key, &house, now); err != nil || len(objectByID(t, f, house.ShelterID).Residents) != 1 {
		t.Fatal(err, f.Objects)
	}
	place.ID = "terceiro"
	if _, _, err = s.Farm(key, &place, now); err == nil || normalizedError(err, "").Code != "no_item" {
		t.Fatal(err)
	}
}

func TestOrderDeliverySurvivesResend(t *testing.T) {
	s, dsn := newTestDatabase(t)
	now := time.Now().UTC()
	u, token, err := s.Register("Lia", "encomenda@example.test", "1234", now)
	if err != nil {
		t.Fatal(err)
	}
	key := services.Digest([]byte(token))
	before, _, err := s.Farm(key, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	order := before.Orders.Open[0]
	// Sobra mercadoria para uma segunda entrega, que não pode acontecer.
	stock := map[string]int{}
	for _, item := range order.Items {
		stock[item.Product] += 2 * item.Quantity
	}
	if _, err := s.DB.Exec(t.Context(), "UPDATE farms SET products=$2 WHERE user_id=$1", u.ID, stock); err != nil {
		t.Fatal(err)
	}
	deliver := func(id string) farm.Command { return farm.Command{ID: id, Type: "deliverOrder", Order: &order.ID} }
	check := func(f farm.Farm) {
		t.Helper()
		if f.Version != before.Version+1 || f.Coins != before.Coins+order.Coins || f.XP != before.XP+order.XP || f.Orders.Delivered != 1 ||
			len(f.Orders.Open) != fair.BaseSlots || f.Orders.Open[0].ID == order.ID || f.Orders.Open[0].ArrivesAt == nil {
			t.Fatal(f.Version, f.Coins, f.XP, f.Orders)
		}
		for _, item := range order.Items {
			if f.Products[item.Product] != item.Quantity {
				t.Fatal(f.Products)
			}
		}
	}
	ids := []string{"entrega-1", "entrega-2"}
	results := make([]error, len(ids))
	done := make(chan struct{})
	for i, id := range ids {
		go func() {
			c := deliver(id)
			_, _, results[i] = s.Farm(key, &c, now)
			done <- struct{}{}
		}()
	}
	accepted := ""
	for range ids {
		<-done
	}
	for i, err := range results {
		if err == nil && accepted == "" {
			accepted = ids[i]
		} else if err == nil || normalizedError(err, "").Code != "unknown_order" {
			t.Fatal(results)
		}
	}
	if accepted == "" {
		t.Fatal(results)
	}
	reopened, err := openStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.DB.Close()
	c := deliver(accepted)
	f, _, err := reopened.Farm(key, &c, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	check(f)
	stored, err := reopened.FarmByUserID(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	check(stored)
}

func TestHelpLimitPerDay(t *testing.T) {
	s, dsn := newTestDatabase(t)
	now := time.Now().UTC()
	owner, ownerToken, err := s.Register("Sol", "sol@example.test", "0000", now)
	if err != nil {
		t.Fatal(err)
	}
	helper, helperToken, err := s.Register("Lua", "lua@example.test", "1234", now)
	if err != nil {
		t.Fatal(err)
	}
	a, b := services.Digest([]byte(ownerToken)), services.Digest([]byte(helperToken))
	if _, _, _, err = s.Friends(a, &FriendAction{Action: "invite", Email: helper.Email}, now); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err = s.Friends(b, &FriendAction{Action: "accept", UserID: owner.ID}, now); err != nil {
		t.Fatal(err)
	}
	crop := testShopItem("acerola")
	if _, err = s.DB.Exec(t.Context(), `UPDATE farms SET xp=$2,inventory='{"acerola":3}' WHERE user_id=$1`, owner.ID, xpRequired(crop.Level)); err != nil {
		t.Fatal(err)
	}
	for i := 2; i < 5; i++ {
		c := farm.Command{ID: "plantar-" + string(rune('0'+i)), Type: "plant", Crop: crop.ID, Plot: address(i)}
		if _, _, err = s.Farm(a, &c, now); err != nil {
			t.Fatal(err)
		}
	}
	at := now.Add(time.Duration(crop.GrowSeconds) * time.Second)
	total := 0
	// Cada passo usa outra sessão. Os dois últimos também reabrem o banco.
	for i, step := range []struct {
		plot int
		at   time.Time
	}{{2, at}, {3, at}, {4, at.Add(24 * time.Hour)}} {
		if i > 0 {
			reopened, err := openStore(dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.DB.Close()
			s = reopened
		}
		_, token, err := s.Login(helper.Email, "1234", step.at)
		if err != nil {
			t.Fatal(err)
		}
		key := services.Digest([]byte(token))
		before, _, err := s.Farm(key, nil, step.at)
		if err != nil {
			t.Fatal(err)
		}
		want := min(crop.XP, before.Help.Limit-before.Help.XP)
		if (want == 0) != (i == 1) || (i == 0 && want == crop.XP) {
			t.Fatal("o cenário precisa esgotar o limite na primeira ajuda", i, before.Help)
		}
		c := farm.Command{ID: "ajuda-" + string(rune('0'+i)), Type: "harvest", Plot: &step.plot}
		v, err := s.Visit(key, owner.ID, &c, step.at)
		if err != nil || v.HelperXP != want || v.Farm.XP != xpRequired(crop.Level)+(i+1)*crop.XP || v.Farm.Coins != 40+(i+1)*10*crop.Reward {
			t.Fatal(i, v.HelperXP, want, v.Farm.XP, v.Farm.Coins, err)
		}
		if repeat, err := s.Visit(key, owner.ID, &c, step.at); err != nil || repeat.HelperXP != 0 || repeat.Helper.XP != v.Helper.XP || repeat.Farm.XP != v.Farm.XP {
			t.Fatal("o reenvio creditou a ajuda de novo", err)
		}
		total += want
		saved, err := s.FarmByUserID(helper.ID)
		if err != nil || saved.XP != total || saved.Help != v.Helper.Help || saved.Help.XP != before.Help.XP+want || saved.Coins != 40 || len(saved.Products) != 0 {
			t.Fatal(i, saved.XP, total, saved.Help, err)
		}
	}
}

// Uma conta migrada que ajuda antes de jogar conserva as encomendas que já viu.
func TestHelpingKeepsUnsavedOrders(t *testing.T) {
	s, _ := newTestDatabase(t)
	now := time.Now().UTC()
	owner, ownerToken, err := s.Register("Sol", "sol@example.test", "0000", now)
	if err != nil {
		t.Fatal(err)
	}
	helper, helperToken, err := s.Register("Lua", "lua@example.test", "1234", now)
	if err != nil {
		t.Fatal(err)
	}
	a, b := services.Digest([]byte(ownerToken)), services.Digest([]byte(helperToken))
	if _, _, _, err = s.Friends(a, &FriendAction{Action: "invite", Email: helper.Email}, now); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err = s.Friends(b, &FriendAction{Action: "accept", UserID: owner.ID}, now); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB.Exec(t.Context(), "UPDATE farms SET orders='{}',help='{}' WHERE user_id=$1", helper.ID); err != nil {
		t.Fatal(err)
	}
	seen, _, err := s.Farm(b, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.Visit(b, owner.ID, &farm.Command{ID: "ajuda", Type: "harvest", Plot: address(1)}, now)
	if err != nil || v.HelperXP == 0 {
		t.Fatal(v.HelperXP, err)
	}
	after, _, err := s.Farm(b, nil, now.Add(time.Hour))
	if err != nil || !reflect.DeepEqual(after.Orders, seen.Orders) {
		t.Fatal(after.Orders, seen.Orders, err)
	}
}
