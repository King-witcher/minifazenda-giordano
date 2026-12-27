package platform

import (
	"context"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"terreno/apps/backend/src/model"
	"terreno/apps/backend/src/services"
	farm "terreno/farm/server/game"
	"terreno/farm/server/game/terrain"
)

func TestDurabilityIsolationAndConcurrentHarvest(t *testing.T) {
	now := time.Now().UTC()
	s, path := newTestDatabase(t)
	_, token, err := s.Register("Lua", "lua@example.test", "minha-senha", now)
	if err != nil {
		t.Fatal(err)
	}
	_, other, err := s.Register("Sol", "sol@example.test", "outra-senha", now)
	if err != nil {
		t.Fatal(err)
	}
	key := services.Digest([]byte(token))
	var wg sync.WaitGroup
	var successes atomic.Int32
	for _, id := range []string{"ação-um", "ação-dois"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := s.Farm(key, &farm.Command{ID: id, Type: "harvest", Plot: address(0)}, now)
			if err == nil {
				successes.Add(1)
			} else if normalizedError(err, "").Code != "empty" {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatal(successes.Load())
	}
	s.DB.Close()
	s, err = openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.DB.Close()
	f, _, err := s.Farm(key, nil, now.Add(time.Minute))
	if err != nil || f.Coins != 40+10*testShopItem("mirtilo").Reward || f.Plots[0].Crop != nil {
		t.Fatal(f, err)
	}
	f, _, err = s.Farm(services.Digest([]byte(other)), nil, now)
	if err != nil || f.Coins != 40 || f.Version != 1 {
		t.Fatal(f, err)
	}
	_, _, err = s.Farm(key, &farm.Command{ID: "tarde", Type: "harvest", Plot: address(1)}, now.Add(model.SessionTTL))
	if err == nil || normalizedError(err, "").Status != 401 {
		t.Fatal("sessão vencida", err)
	}
}

func TestShopInventoryAndGreenCurrency(t *testing.T) {
	now := time.Now().UTC()
	s := testStore(t)
	u, token, err := s.Register("Lia", "lia@teste.local", "roca-teste", now)
	if err != nil {
		t.Fatal(err)
	}
	key := services.Digest([]byte(token))
	carrot, fenceItem := testShopItem("cenoura"), testShopItem("cerca")
	if _, err := s.DB.Exec(t.Context(), "UPDATE farms SET coins=$2 WHERE user_id=$1", u.ID, carrot.Price); err != nil {
		t.Fatal(err)
	}
	apply := func(c farm.Command, at time.Time) farm.Farm {
		t.Helper()
		f, _, err := s.Farm(key, &c, at)
		if err != nil {
			t.Fatal(c, err)
		}
		return f
	}
	plant := farm.Command{ID: "plant", Type: "plant", Plot: address(4), Crop: "cenoura"}
	buy := farm.Command{ID: "buy", Type: "buy", Item: "cenoura"}
	if _, _, err := s.Farm(key, &buy, now); err == nil || normalizedError(err, "").Code != "plant_only" {
		t.Fatal(err)
	}
	planted := apply(plant, now)
	replay := apply(plant, now)
	if replay.Version != planted.Version || replay.Inventory["cenoura"] != 0 || replay.Coins != 0 {
		t.Fatal(replay)
	}
	harvested := apply(farm.Command{ID: "harvest", Type: "harvest", Plot: address(4)}, now.Add(time.Duration(carrot.GrowSeconds)*time.Second))
	if harvested.GreenCoins != 5 || harvested.XP != carrot.XP || harvested.Coins != 10*carrot.Reward {
		t.Fatal(harvested)
	}
	fence := apply(farm.Command{ID: "fence", Type: "buy", Item: "cerca"}, now)
	if fence.GreenCoins != 5 || fence.Inventory["cerca"] != 1 || fence.Coins != harvested.Coins-fenceItem.Price {
		t.Fatal(fence)
	}
	if _, _, err := s.Farm(key, &farm.Command{ID: "bad", Type: "buy", Item: "inexistente"}, now); err == nil {
		t.Fatal("item inexistente aceito")
	}
	// O saldo em ouro não cobre a falta de notas.
	notes := testShopItem("adubo").Price - 1
	if _, err := s.DB.Exec(context.Background(), "UPDATE farms SET xp=$2,green_coins=$3 WHERE user_id=$1", u.ID, xpRequired(100), notes); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Farm(key, &farm.Command{ID: "expensive", Type: "buy", Item: "adubo"}, now); err == nil || normalizedError(err, "").Code != "insufficient_funds" {
		t.Fatal(err)
	}
	saved, _, err := s.Farm(key, nil, now)
	if err != nil || saved.Version != fence.Version || saved.GreenCoins != notes || saved.Coins != fence.Coins {
		t.Fatal(saved, err)
	}
	// Prepare saldo para exatamente uma lagoa e dispute a compra em duas abas.
	if _, err := s.DB.Exec(context.Background(), "UPDATE farms SET coins=$2 WHERE user_id=$1", u.ID, testShopItem("lagoa").Price); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for _, id := range []string{"compra1", "compra2"} {
		go func() {
			_, _, err := s.Farm(key, &farm.Command{ID: id, Type: "buy", Item: "lagoa"}, now)
			results <- err
		}()
	}
	accepted := 0
	for range 2 {
		err := <-results
		if err == nil {
			accepted++
		} else if normalizedError(err, "").Code != "insufficient_funds" {
			t.Fatal(err)
		}
	}
	final, _, err := s.Farm(key, nil, now)
	if err != nil || accepted != 1 || final.Inventory["lagoa"] != 1 || final.GreenCoins != notes || final.Coins != 0 {
		t.Fatal(final, accepted, err)
	}
}

func TestRemocaoPersisteTerrenoVazio(t *testing.T) {
	now := time.Now().UTC()
	s := testStore(t)
	_, token, err := s.Register("Lia", "lia@example.test", "1234", now)
	if err != nil {
		t.Fatal(err)
	}
	key := services.Digest([]byte(token))
	run := func(cmd farm.Command) farm.Farm {
		t.Helper()
		f, _, err := s.Farm(key, &cmd, now)
		if err != nil {
			t.Fatal(cmd, err)
		}
		return f
	}
	for i := range 12 {
		if i < 2 {
			run(farm.Command{ID: "colher-" + strconv.Itoa(i), Type: "harvest", Plot: &i})
		}
		run(farm.Command{ID: "remover-" + strconv.Itoa(i), Type: "removePlot", Plot: &i})
	}
	for _, o := range farm.New(now).Objects {
		run(farm.Command{ID: o.ID, Type: "removeObject", Object: o.ID})
	}
	f, _, err := s.Farm(key, nil, now)
	if err != nil || len(f.Plots) != 0 || len(f.Objects) != 0 || f.Inventory["base-curral"] != 1 {
		t.Fatal(f, err)
	}
	f = run(farm.Command{ID: "novo", Type: "till", Col: address(0), Row: address(0)})
	if len(f.Plots) != 1 || f.Plots[0].ID < 12 {
		t.Fatal("reutilizou ID removido")
	}
	run(farm.Command{ID: "semear", Type: "plant", Plot: &f.Plots[0].ID, Crop: "cenoura"})
}

func TestExpansaoDuasDirecoesEConcorrencia(t *testing.T) {
	now := time.Now().UTC()
	s := testStore(t)
	a := newApp(s, false)
	portal := httptest.NewServer(a.handler(t.TempDir()))
	defer portal.Close()
	player, token, err := s.Register("Ana", "ana@teste.local", "senha-terreno", now)
	if err != nil {
		t.Fatal(err)
	}
	key := services.Digest([]byte(token))
	f, _, err := s.Farm(key, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range f.Objects {
		if _, _, err := s.Farm(key, &farm.Command{ID: "arado-" + o.ID, Type: "till", Col: &o.Col, Row: &o.Row}, now); err == nil || normalizedError(err, "").Code != "blocked_cell" {
			t.Fatal(o, err)
		}
	}
	if f.Bounds != (farm.Bounds{MinCol: -2, MaxCol: 5, MinRow: -2, MaxRow: 5}) {
		t.Fatal(f.Bounds)
	}
	for _, dir := range []string{"north", "west", "diagonal", ""} {
		cmd := farm.Command{ID: "rejeitar-" + dir, Type: "expand", Direction: dir}
		if _, _, err := s.Farm(key, &cmd, now); err == nil || normalizedError(err, "").Code != "invalid_direction" {
			t.Fatal(dir, err)
		}
	}
	restricted := farm.Command{ID: "nivel", Type: "expand", Direction: "east"}
	if _, _, err := s.Farm(key, &restricted, now); err == nil || normalizedError(err, "").Code != "level_locked" {
		t.Fatal("expansão antes do nível quatro")
	}
	// A faixa ao leste mede 2 × 8 e a do sul, já com o terreno mais largo, 10 × 2.
	eastCoins, _ := terrain.ExpansionPrice(16, 0)
	_, southNotes := terrain.ExpansionPrice(20, 1)
	if _, err := s.DB.Exec(context.Background(), "UPDATE farms SET xp=$1, green_coins=$2, coins=$3 WHERE user_id=$4", xpRequired(8), southNotes, eastCoins+40, player.ID); err != nil {
		t.Fatal(err)
	}
	for _, d := range []struct {
		dir      string
		col, row int
	}{{"east", 7, 0}, {"south", 0, 7}} {
		till := farm.Command{ID: "pá-" + d.dir, Type: "till", Col: &d.col, Row: &d.row}
		if _, _, err := s.Farm(key, &till, now); err == nil || normalizedError(err, "").Code != "outside_bounds" {
			t.Fatal(d, err)
		}
		cmd := farm.Command{ID: d.dir, Type: "expand", Direction: d.dir}
		if d.dir == "east" {
			cmd.Currency = "coins"
			cmd.ExpectedPrice = eastCoins
		}
		for range 2 {
			expanded, _, err := s.Farm(key, &cmd, now)
			if err != nil || expanded.Version != f.Version+1 || d.col > expanded.Bounds.MaxCol || d.row > expanded.Bounds.MaxRow {
				t.Fatal(expanded.Bounds, expanded.Version, err)
			}
		}
		f, _, err = s.Farm(key, &till, now)
		if err != nil {
			t.Fatal(err)
		}
		p := f.Plots[len(f.Plots)-1]
		if p.Col != d.col || p.Row != d.row || p.Stage != "empty" {
			t.Fatal(p)
		}
		repeat, _, err := s.Farm(key, &till, now)
		if err != nil || repeat.Version != f.Version || len(repeat.Plots) != len(f.Plots) {
			t.Fatal(repeat, err)
		}
	}
	results := make(chan error, 2)
	for _, id := range []string{"A", "B"} {
		go func() {
			_, _, err := s.Farm(key, &farm.Command{ID: id, Type: "till", Col: address(1), Row: address(-1)}, now)
			results <- err
		}()
	}
	count := 0
	for range 2 {
		err := <-results
		if err == nil {
			count++
		} else if normalizedError(err, "").Code != "already_tilled" {
			t.Fatal(err)
		}
	}
	f, _, err = s.Farm(key, nil, now)
	if err != nil || count != 1 || f.GreenCoins != 0 || len(f.Plots) != 15 || f.Bounds != (farm.Bounds{MinCol: -2, MaxCol: 7, MinRow: -2, MaxRow: 7}) || f.Coins != 40 {
		t.Fatal(count, f, err)
	}
}
