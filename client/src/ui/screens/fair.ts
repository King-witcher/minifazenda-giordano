import { requiredElement } from "@platform/components/index";
import type {
  FairOrder,
  FairRules,
  Farm,
  FarmCommand,
  GameState,
} from "../../entities/model.ts";
import { greenNotes } from "../../entities/model.ts";
import { duration } from "../../systems/farming/crops.ts";
import {
  canDeliver,
  hasArrived,
  orderLines,
  prizeProgress,
} from "../../systems/inventory/fair.ts";
import { productName } from "../../systems/inventory/products.ts";
import type { gamePanels } from "../components/panels.ts";
import { productArt } from "../components/product-art.ts";
import { currencyIcon } from "../hud/currency.ts";
import "./fair.css";

interface Actions {
  enter(): void;
  send(command: FarmCommand): Promise<unknown>;
}

const markup = `
  <p class="fair-intro">Cada safra madura rende uma cesta. Árvores e animais também abastecem a banca.</p>
  <section class="fair-prize"><p></p><progress aria-label="Entregas para o próximo prêmio"></progress></section>
  <p class="fair-message" role="status"></p>
  <ol class="fair-orders" aria-label="Encomendas"></ol>
  <p class="fair-waits"></p>`;

const number = (value: number) => value.toLocaleString("pt-BR");
const wait = (seconds: number) => duration(seconds).replaceAll(" ", "\u00a0");

export function fairStall(
  state: GameState,
  actions: Actions,
  panels: ReturnType<typeof gamePanels>,
  rules: FairRules,
) {
  let refresh: (() => void) | undefined;

  function open() {
    if (state.visiting) return;
    if (!state.user) {
      const body = panels.open(
        "fair",
        "Feira",
        '<p class="fair-intro">Os fregueses fazem encomendas para quem tem uma roça. Entre para receber as suas.</p><button type="button" class="button primary">Entrar</button>',
      );
      requiredElement(body, "button").onclick = actions.enter;
      return;
    }
    const body = panels.open("fair", "Feira", markup);
    const list = requiredElement<HTMLElement>(body, ".fair-orders");
    const message = requiredElement(body, ".fair-message");
    const prize = requiredElement(body, ".fair-prize p");
    const meter = requiredElement(body, "progress");
    requiredElement(body, ".fair-waits").textContent =
      `Depois de uma entrega, a vaga recebe outro freguês em ${wait(rules.refillSeconds)}. Se você dispensar, em ${wait(rules.skipSeconds)}.`;
    meter.max = rules.prizeEvery;
    let pending = false;
    let shown = "";
    const now = () => Date.now() + state.offset;

    async function send(type: "deliverOrder" | "skipOrder", order: FairOrder) {
      if (pending || !state.farm) return;
      const { left } = prizeProgress(
        state.farm.orders.delivered,
        rules.prizeEvery,
      );
      pending = true;
      message.textContent = "Salvando…";
      update();
      try {
        await actions.send({ type, order: order.id });
        message.textContent =
          type === "skipOrder"
            ? `Freguês dispensado. Outro chega em ${wait(rules.skipSeconds)}.`
            : `Encomenda entregue · +${number(order.coins)} moedas · +${number(order.xp)} XP${left === 1 ? ` · +${greenNotes(rules.prizeNotes)}` : ""}`;
      } catch (error) {
        message.textContent =
          error instanceof Error ? error.message : "Tente novamente.";
      } finally {
        pending = false;
        update();
      }
    }

    function ticket(order: FairOrder, slot: number, farm: Farm) {
      const card = document.createElement("li");
      card.className = "fair-order";
      card.dataset.slot = String(slot);
      card.tabIndex = -1;
      if (!hasArrived(order, now())) {
        card.classList.add("vacant");
        card.innerHTML = "Próximo freguês chega em <time></time>";
        requiredElement(card, "time").dataset.arrivesAt = order.arrivesAt;
        return card;
      }
      const ready = canDeliver(order, farm.products, now());
      card.classList.toggle("ready", ready);
      card.innerHTML = `<h3></h3><ul class="fair-items"></ul>
        <p class="fair-reward"><span class="sr-only">Pagamento: </span>${currencyIcon("coins")}<b></b><span class="sr-only"> moedas e </span><b class="fair-xp"></b></p>
        <div class="fair-actions"></div>`;
      const title = `Encomenda ${slot + 1}`;
      requiredElement(card, "h3").textContent = title;
      const [coins, xp] = card.querySelectorAll(".fair-reward b");
      coins.textContent = number(order.coins);
      xp.textContent = `★ ${number(order.xp)} XP`;
      const items = requiredElement(card, ".fair-items");
      for (const { product, have, need, missing } of orderLines(
        order,
        farm.products,
      )) {
        const line = document.createElement("li");
        line.dataset.product = product;
        line.classList.toggle("complete", !missing);
        const name = document.createElement("span");
        name.textContent = productName(product);
        const count = document.createElement("b");
        count.innerHTML =
          '<span aria-hidden="true"></span><span class="sr-only"></span>';
        count.children[0].textContent = `${missing ? "" : "✓ "}${number(have)}/${need}`;
        count.children[1].textContent = ` · você tem ${have} de ${need}`;
        line.append(productArt(product), name, count);
        items.append(line);
      }
      const controls = requiredElement(card, ".fair-actions");
      for (const [type, label] of [
        ["skipOrder", "Dispensar"],
        ["deliverOrder", "Entregar"],
      ] as const) {
        const button = document.createElement("button");
        button.type = "button";
        button.className =
          type === "deliverOrder" ? "button primary" : "button";
        button.dataset.action = type;
        button.textContent = label;
        button.setAttribute("aria-label", `${label} · ${title}`);
        button.disabled =
          pending ||
          state.status !== "Sincronizado" ||
          (type === "deliverOrder" && !ready);
        button.onclick = () => send(type, order);
        controls.append(button);
      }
      return card;
    }

    function draw(farm: Farm) {
      // A troca do pedido remove o botão usado. O foco fica na mesma vaga.
      const active = document.activeElement;
      const held =
        active instanceof HTMLElement && list.contains(active) ? active : null;
      const slot = held?.closest<HTMLElement>("[data-slot]")?.dataset.slot;
      const action = held?.dataset.action;
      list.replaceChildren(
        ...farm.orders.open.map((order, i) => ticket(order, i, farm)),
      );
      if (slot !== undefined) {
        const card = list.querySelector<HTMLElement>(`[data-slot="${slot}"]`);
        const target =
          card?.querySelector<HTMLElement>(
            `[data-action="${action}"]:enabled`,
          ) ?? card;
        target?.focus({ preventScroll: true });
      }
      const { done, left } = prizeProgress(
        farm.orders.delivered,
        rules.prizeEvery,
      );
      meter.value = done;
      prize.textContent = `${left === 1 ? "Falta 1 entrega" : `Faltam ${left} entregas`} para ganhar ${greenNotes(rules.prizeNotes)}`;
    }

    function update() {
      const farm = state.farm;
      if (!list.isConnected || !farm) return;
      const time = now();
      const key = JSON.stringify([
        farm.orders,
        farm.orders.open.map((order) => [
          hasArrived(order, time),
          orderLines(order, farm.products),
        ]),
        pending,
        state.status,
      ]);
      if (key !== shown) {
        shown = key;
        draw(farm);
      }
      for (const clock of list.querySelectorAll<HTMLElement>(
        "[data-arrives-at]",
      )) {
        const left = Date.parse(clock.dataset.arrivesAt ?? "") - time;
        const label = wait(Math.max(1, Math.ceil(left / 1000)));
        if (clock.textContent !== label) clock.textContent = label;
      }
    }
    refresh = update;
    update();
  }
  return { open, update: () => refresh?.() };
}
