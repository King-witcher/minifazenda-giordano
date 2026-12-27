import type { Farm } from "../../entities/model.ts";

const dayInBrazil = new Intl.DateTimeFormat("en-CA", {
  timeZone: "America/Sao_Paulo",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

// O registro pertence ao dia gravado pelo servidor. Depois da virada em
// Brasília, a contagem recomeça mesmo antes da próxima resposta.
export function helpToday({ day, xp, limit }: Farm["help"], now: number) {
  const earned = dayInBrazil.format(now) === day ? Math.min(xp, limit) : 0;
  return { earned, limit, full: earned >= limit };
}
