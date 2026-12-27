import { renderWorldItem } from "../../rendering/camera/world.ts";
import { itemSvg } from "../../rendering/characters/work-items.ts";
import { renderSeed } from "../../rendering/environment/crops.ts";
import { crops } from "../../systems/farming/crops.ts";
import { collectionOf } from "../../systems/interaction/interaction.ts";
import { productTrees } from "../../systems/inventory/products.ts";

// Cultura e fruta usam o desenho da loja. Os demais produtos usam o objeto de coleta.
export function productArt(product: string) {
  const art = document.createElement("span");
  art.className = "item-art";
  art.setAttribute("aria-hidden", "true");
  const tree = productTrees[product];
  if (!tree && !Object.hasOwn(crops, product)) {
    art.innerHTML = `<svg viewBox="-3 -3 42 42" stroke-linejoin="round">${itemSvg(collectionOf(product))}</svg>`;
    return art;
  }
  const canvas = document.createElement("canvas");
  if (tree) renderWorldItem(canvas, tree);
  else renderSeed(canvas, product);
  art.append(canvas);
  return art;
}
