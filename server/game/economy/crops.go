package economy

// NoteValue é a referência em ouro de uma nota verde. Orienta os preços da
// loja e a revenda. Os saldos continuam separados e não são conversíveis.
const NoteValue = 1500

const DosesPerBag = 9

func HarvestUnits(fertilized bool) int {
	if fertilized {
		return 13
	}
	return 10
}
