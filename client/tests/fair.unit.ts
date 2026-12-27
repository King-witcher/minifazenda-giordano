import assert from "node:assert/strict";
import test from "node:test";
import type { FairOrder } from "../src/entities/model.ts";
import { loadRules } from "../src/systems/farming/crops.ts";
import {
  canDeliver,
  hasArrived,
  orderLines,
  prizeProgress,
  readyOrders,
} from "../src/systems/inventory/fair.ts";
import { productName } from "../src/systems/inventory/products.ts";

const now = Date.parse("2026-12-27T12:00:00Z");
const order: FairOrder = {
  id: 1,
  items: [
    { product: "milho", quantity: 3 },
    { product: "ovo", quantity: 1 },
  ],
  coins: 900,
  xp: 12,
};
const later = { ...order, id: 2, arrivesAt: "2026-12-27T12:00:01Z" };

test("a entrega exige todos os produtos na quantidade pedida", () => {
  assert.deepEqual(orderLines(order, { milho: 2 }), [
    { product: "milho", have: 2, need: 3, missing: 1 },
    { product: "ovo", have: 0, need: 1, missing: 1 },
  ]);
  assert.equal(canDeliver(order, { milho: 3 }, now), false);
  assert.equal(canDeliver(order, { milho: 3, ovo: 1 }, now), true);
  assert.equal(canDeliver(order, { milho: 9, ovo: 4 }, now), true);
});

test("a vaga só mostra a encomenda no instante da chegada", () => {
  const products = { milho: 3, ovo: 1 };
  assert.equal(hasArrived(order, now), true);
  assert.equal(hasArrived(later, now), false);
  assert.equal(hasArrived(later, now + 1000), true);
  const orders = { open: [order, later], delivered: 0, next: 3 };
  assert.equal(readyOrders({ orders, products }, now), 1);
  assert.equal(readyOrders({ orders, products }, now + 1000), 2);
  assert.equal(readyOrders({ orders, products: {} }, now + 1000), 0);
});

test("o progresso do prêmio recomeça após a décima entrega", () => {
  assert.deepEqual(prizeProgress(0, 10), { done: 0, left: 10 });
  assert.deepEqual(prizeProgress(9, 10), { done: 9, left: 1 });
  assert.deepEqual(prizeProgress(20, 10), { done: 0, left: 10 });
  assert.deepEqual(prizeProgress(27, 10), { done: 7, left: 3 });
});

test("cestas usam o nome da cultura e os demais produtos têm nome próprio", () => {
  const seed = {
    cost: 5,
    tier: 1,
    reward: 2,
    xp: 1,
    growSeconds: 60,
    level: 1,
    currency: "coins",
  } as const;
  loadRules(
    ["mirtilo", "milho"].map((id) => ({ ...seed, id })),
    undefined,
  );
  assert.equal(productName("milho"), "Milho");
  assert.equal(productName("la"), "Lã");
  assert.equal(productName("frete"), "Vale de frete");
  assert.equal(productName("maca"), "Maçã");
});
