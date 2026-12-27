import assert from "node:assert/strict";
import test from "node:test";
import { type Farm, initialBounds } from "../src/entities/model.ts";
import { expansionOffer } from "../src/systems/construction/expansion.ts";
import { helpToday } from "../src/systems/interaction/help.ts";
import { interaction } from "../src/systems/interaction/interaction.ts";
import {
  drumGallons,
  giftQuantity,
  isCellPiece,
  isSeedPack,
  piecesLeft,
} from "../src/systems/inventory/items.ts";

test("cada expansão cobra 1.000 moedas a mais por quadrado e converte em notas", () => {
  const rich = [1000, 1e9] as const;
  assert.equal(expansionOffer(initialBounds, 3, ...rich), null);
  const first = expansionOffer(initialBounds, 4, ...rich);
  assert.equal(first?.south?.cells, 16);
  assert.equal(first?.south?.coins, 16000);
  assert.equal(first?.south?.greenCoins, 11);
  const wider = { ...initialBounds, maxCol: initialBounds.maxCol + 2 };
  const second = expansionOffer(wider, 8, ...rich);
  assert.equal(second?.south?.coins, 40000);
  assert.equal(second?.south?.greenCoins, 27);
  assert.equal(second?.east?.coins, 32000);
  assert.equal(second?.east?.greenCoins, 22);
  const short = expansionOffer(initialBounds, 4, 10, 16000);
  assert.deepEqual(short?.south?.affordable, {
    coins: true,
    greenCoins: false,
  });
  assert.equal(expansionOffer(initialBounds, 4, 10, 15999), null);
});

test("o tambor não conta como pacote de sementes e rende mais com a oficina", () => {
  const fuel = { category: "insumos", packSize: 8 };
  assert.equal(isSeedPack(fuel), false);
  assert.equal(isSeedPack({ category: "sementes", packSize: 15 }), true);
  assert.equal(isSeedPack({ category: "sementes" }), false);
  assert.equal(drumGallons(fuel), 8);
  assert.equal(drumGallons(fuel, [{ kind: "moinho" }]), 8);
  assert.equal(drumGallons(fuel, [{ kind: "oficina" }]), 12);
});

test("as peças disponíveis seguem o saldo na compra e o caderno na colocação", () => {
  const fence = { id: "cerca", price: 40, currency: "coins" } as const;
  const farm: Pick<Farm, "inventory" | "objects" | "coins" | "greenCoins"> = {
    coins: 130,
    greenCoins: 0,
    inventory: { cerca: 5 },
    objects: [1, 2].map((n) => ({
      id: `item-cerca-${n}`,
      kind: "cerca",
      col: n,
      row: 0,
      blocking: true,
      quantity: 1,
    })),
  };
  assert.equal(piecesLeft(farm, fence, false), 3);
  assert.equal(piecesLeft(farm, fence, true), 3);
  assert.equal(piecesLeft({ ...farm, coins: 39 }, fence, false), 0);
  assert.equal(piecesLeft({ ...farm, inventory: {} }, fence, true), -2);
  assert.equal(isCellPiece({ category: "decoracoes" }), true);
  assert.equal(isCellPiece({ category: "construcoes" }), false);
});

test("a peça na mão ocupa só o chão livre da própria fazenda", () => {
  for (const tool of ["piece:buy:cerca", "piece:place:lagoa"] as const) {
    const at = (visiting: boolean) =>
      interaction(undefined, undefined, tool, visiting, 0).left;
    assert.equal(at(false), "place");
    assert.equal(at(true), undefined);
    const fence = {
      id: "item-cerca",
      kind: "cerca",
      col: 0,
      row: 0,
      blocking: true,
      quantity: 1,
    };
    assert.equal(interaction(undefined, fence, tool, false, 0).left, undefined);
  }
});

test("o presente multiplica sementes e demais itens por escalas próprias", () => {
  const reward = { seedScale: 5, itemScale: 2 };
  assert.equal(giftQuantity(4, { category: "sementes" }, reward), 20);
  assert.equal(giftQuantity(1, { category: "animais" }, reward), 2);
  assert.equal(giftQuantity(2, undefined, reward), 4);
});

test("a ajuda do dia respeita o limite e vira à meia-noite de Brasília", () => {
  const help = { day: "2026-12-27", xp: 25, limit: 40 };
  const lastMinute = Date.parse("2026-12-28T02:59:00Z");
  assert.deepEqual(helpToday(help, lastMinute), {
    earned: 25,
    limit: 40,
    full: false,
  });
  assert.equal(helpToday({ ...help, xp: 40 }, lastMinute).full, true);
  assert.deepEqual(helpToday({ ...help, xp: 40 }, lastMinute + 60000), {
    earned: 0,
    limit: 40,
    full: false,
  });
});
