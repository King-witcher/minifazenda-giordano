import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";
import type { Item } from "../../client/src/entities/model.ts";
import {
  crops,
  loadRules,
  visitingFarm,
} from "../../client/src/systems/farming/crops.ts";
import {
  isCellPiece,
  isSeedPack,
} from "../../client/src/systems/inventory/items.ts";
import { productName } from "../../client/src/systems/inventory/products.ts";

const items: Item[] = JSON.parse(
  await readFile(
    new URL("../../shared/catalogs/items.json", import.meta.url),
    "utf8",
  ),
);

test("o cliente reconhece as sementes do catálogo compartilhado e monta a visita", () => {
  const seeds = items.filter((item) => item.category === "sementes");
  loadRules(
    seeds.map((item) => {
      assert.ok(item.tier);
      return { ...item, tier: item.tier, cost: item.price };
    }),
    undefined,
  );
  for (const seed of seeds) {
    const crop = crops[seed.id];
    assert.ok(crop, seed.id);
    assert.equal(crop.seconds, seed.growSeconds);
    assert.equal(crop.currency, seed.currency);
    assert.equal(crop.packSize, seed.packSize ?? 1);
    assert.notEqual(productName(seed.id), seed.id);
  }
  for (const plot of visitingFarm().plots) {
    if (!plot.crop) continue;
    assert.ok(plot.readyAt && plot.plantedAt);
    const duration = Date.parse(plot.readyAt) - Date.parse(plot.plantedAt);
    assert.equal(duration, crops[plot.crop].seconds * 1000);
  }
});

test("o cliente separa pacotes de sementes, tambores e peças do catálogo", () => {
  const packs = items.filter(isSeedPack).map((item) => item.id);
  assert.deepEqual(packs, ["pitaya"]);
  const fuel = items.find((item) => item.id === "gasolina");
  assert.ok(fuel?.packSize && fuel.coinPrice);
  const pieces = items.filter(isCellPiece);
  assert.ok(pieces.some((item) => item.id === "caminho"));
  for (const piece of pieces) assert.ok(piece.price > 0, piece.id);
});
