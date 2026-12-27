import type { Farm } from "../../client/src/entities/model.ts";
import { shopCatalog } from "./catalog.ts";
import { expect, prepareFarm, test, testUrl } from "./platform.ts";

test("a feira entrega uma encomenda, paga e aguarda o próximo freguês", async ({
  page,
}) => {
  const base = testUrl();
  const registration = await page.request.post(`${base}/api/register`, {
    data: {
      name: "Zilda",
      email: `feira-${crypto.randomUUID()}@example.test`,
      password: "7712",
    },
  });
  expect(registration.status()).toBe(201);
  const { fair } = await shopCatalog(page);
  const read = async (): Promise<Farm> =>
    (await (await page.request.get(`${base}/api/farm`)).json()).farm;
  const [order] = (await read()).orders.open;
  const products = Object.fromEntries(
    order.items.map(({ product, quantity }) => [product, quantity]),
  );
  prepareFarm(
    (await registration.json()).user.id,
    `products='${JSON.stringify(products)}'::jsonb`,
  );
  await page.goto(`${base}/#fazenda`);
  await expect(page.locator("#connection")).toHaveText("Sincronizado");
  await expect(page.locator("#fair .fair-count")).toBeVisible();
  await page.locator("#fair").click();
  const cards = page.locator(".fair-order");
  await expect(cards).toHaveCount(3);
  await expect(page.locator(".fair-prize")).toContainText(
    `Faltam ${fair.prizeEvery} entregas`,
  );
  await cards
    .first()
    .getByRole("button", { name: "Entregar · Encomenda 1" })
    .click();
  await expect(page.locator(".fair-message")).toContainText(
    "Encomenda entregue",
  );
  await expect(cards.first()).toContainText("Próximo freguês chega em");
  await expect(page.locator(".fair-prize")).toContainText(
    `Faltam ${fair.prizeEvery - 1} entregas`,
  );
  await expect(page.locator("#coins")).toHaveText(String(40 + order.coins));
  await expect(page.locator("#level")).toContainText(`${order.xp} XP`);
  await page.getByRole("button", { name: "Dispensar · Encomenda 2" }).click();
  await expect(page.locator(".fair-message")).toContainText(
    "Freguês dispensado",
  );
  await expect(page.locator(".fair-order.vacant")).toHaveCount(2);
  await page.reload();
  await expect(page.locator("#coins")).toHaveText(String(40 + order.coins));
  const saved = await read();
  expect(saved.products).toEqual({});
  expect(saved.orders.delivered).toBe(1);
});
