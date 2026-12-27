import type { Catalog, Farm, Item, WorldObject } from "../../entities/model.ts";

export const isSeedPack = (item: Pick<Item, "category" | "packSize">) =>
  item.category === "sementes" && (item.packSize ?? 1) > 1;

// Decorações ocupam uma célula escolhida pelo jogador, uma peça por vez.
export const isCellPiece = (item: Pick<Item, "category">) =>
  item.category === "decoracoes";

// A oficina no mapa aumenta em metade o rendimento do tambor.
export function drumGallons(
  item: Pick<Item, "packSize">,
  objects: readonly Pick<WorldObject, "kind">[] = [],
) {
  const base = item.packSize ?? 1;
  return objects.some((o) => o.kind === "oficina")
    ? base + Math.floor(base / 2)
    : base;
}

export function storedUnits(
  farm: Pick<Farm, "inventory" | "objects">,
  id: string,
) {
  const placed = farm.objects.reduce(
    (sum, o) =>
      o.kind === id && !o.id.startsWith("base-") ? sum + o.quantity : sum,
    0,
  );
  return (farm.inventory[id] ?? 0) - placed;
}

// Quantas peças ainda cabem no saldo ou no estoque do caderno.
export function piecesLeft(
  farm: Pick<Farm, "inventory" | "objects" | "coins" | "greenCoins">,
  item: Pick<Item, "id" | "price" | "currency">,
  stored: boolean,
) {
  return stored
    ? storedUnits(farm, item.id)
    : Math.floor(farm[item.currency] / item.price);
}

// O catálogo traz a quantidade básica. O nível multiplica o presente entregue.
export const giftQuantity = (
  base: number,
  item: Pick<Item, "category"> | undefined,
  reward: Pick<Catalog["rewards"][number], "seedScale" | "itemScale">,
) =>
  base * (item?.category === "sementes" ? reward.seedScale : reward.itemScale);
