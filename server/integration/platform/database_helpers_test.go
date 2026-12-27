package platform

import (
	"context"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"terreno/apps/backend/src/identifier"
	farm "terreno/farm/server/game"
)

func isolatedTestDSN(t *testing.T) string {
	t.Helper()
	base := os.Getenv("ROCA_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("configure ROCA_TEST_DATABASE_URL para testar PostgreSQL real")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	schema := "roca_test_" + identifier.Hex(8)
	if _, err = admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String()
}

func newTestDatabase(t *testing.T) (*store, string) {
	t.Helper()
	dsn := isolatedTestDSN(t)
	s, err := openStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.DB.Close)
	return s, dsn
}

// Grava uma fazenda nas versões 18 a 23 do banco, que ainda não têm a feira.
func insertBeforeFair(ctx context.Context, tx pgx.Tx, id string, f farm.Farm) error {
	_, err := tx.Exec(ctx, `INSERT INTO farms (user_id,coins,green_coins,xp,version,plots,avatar,inventory,min_col,max_col,min_row,max_row,objects,products,level_prizes,young_animals)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`, id, f.Coins, f.GreenCoins, f.XP, f.Version, f.Plots, f.Avatar, f.Inventory,
		f.Bounds.MinCol, f.Bounds.MaxCol, f.Bounds.MinRow, f.Bounds.MaxRow, f.Objects, f.Products, f.LevelPrizes, f.YoungAnimals)
	return err
}

func testStore(t *testing.T) *store { t.Helper(); s, _ := newTestDatabase(t); return s }
