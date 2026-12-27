import { crops } from "../farming/crops.ts";

const names: Readonly<Record<string, string>> = {
  ovo: "Ovo",
  leite: "Leite",
  la: "Lã",
  trufa: "Trufa",
  frete: "Vale de frete",
  maca: "Maçã",
  manga: "Manga",
  coco: "Coco",
  banana: "Banana",
  cereja: "Cereja",
  caju: "Caju",
  caja: "Cajá",
  goiaba: "Goiaba",
};

// Cestas usam o identificador da cultura. Árvores e animais têm nomes próprios.
export const productName = (id: string) => names[id] ?? crops[id]?.name ?? id;

export const productTrees: Readonly<Record<string, string>> = {
  maca: "macieira",
  manga: "mangueira",
  coco: "coqueiro",
  banana: "bananeira",
  cereja: "cerejeira",
  caju: "cajueiro",
  caja: "cajazeira",
  goiaba: "goiabeira",
};
