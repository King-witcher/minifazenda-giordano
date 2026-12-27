package terrain

import "terreno/farm/server/game/economy"

const CoinsPerCell = 1000

// ExpansionPrice cobra 1.000 moedas por quadrado na primeira faixa e soma
// 1.000 a cada expansão já feita. As notas seguem o mesmo valor de referência.
func ExpansionPrice(cells, expansions int) (coins, notes int) {
	coins = cells * CoinsPerCell * (expansions + 1)
	return coins, (coins + economy.NoteValue - 1) / economy.NoteValue
}
