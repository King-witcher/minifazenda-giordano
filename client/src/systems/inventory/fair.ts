import type { FairOrder, Farm } from "../../entities/model.ts";

type Products = Farm["products"];

// Uma encomenda com chegada futura ocupa a vaga sem revelar o pedido.
export const hasArrived = (order: FairOrder, now: number) =>
  !order.arrivesAt || Date.parse(order.arrivesAt) <= now;

export const orderLines = (order: FairOrder, products: Products) =>
  order.items.map(({ product, quantity }) => {
    const have = products[product] ?? 0;
    return {
      product,
      have,
      need: quantity,
      missing: Math.max(0, quantity - have),
    };
  });

export const canDeliver = (order: FairOrder, products: Products, now: number) =>
  hasArrived(order, now) &&
  orderLines(order, products).every((line) => !line.missing);

export const readyOrders = (
  { orders, products }: Pick<Farm, "orders" | "products">,
  now: number,
) => orders.open.filter((order) => canDeliver(order, products, now)).length;

export function prizeProgress(delivered: number, every: number) {
  const done = delivered % every;
  return { done, left: every - done };
}
