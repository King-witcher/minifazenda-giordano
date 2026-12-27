package production

const hourSeconds = 60 * 60
const daySeconds = 24 * hourSeconds

func Rules() map[string]Rule {
	return map[string]Rule{
		"macieira":       {"maca", "Maçã", 2 * daySeconds, 300, 3},
		"bananeira":      {"banana", "Banana", 2 * daySeconds, 320, 3},
		"mangueira":      {"manga", "Manga", 3 * daySeconds, 500, 4},
		"coqueiro":       {"coco", "Coco", 4 * daySeconds, 770, 6},
		"cerejeira":      {"cereja", "Cereja", 3 * daySeconds, 600, 5},
		"cajueiro":       {"caju", "Caju", 5 * daySeconds, 1150, 9},
		"cajazeira":      {"caja", "Cajá", 6 * daySeconds, 1600, 13},
		"goiabeira":      {"goiaba", "Goiaba", 4 * daySeconds, 1160, 9},
		"galinha":        {"ovo", "Ovo", 24 * hourSeconds, 260, 1},
		"galinha-branca": {"ovo", "Ovo", 12 * hourSeconds, 145, 1},
		"porco":          {"trufa", "Trufa", 12 * hourSeconds, 155, 1},
		"vaca":           {"leite", "Leite", 24 * hourSeconds, 325, 2},
		"nelore":         {"leite", "Leite", 16 * hourSeconds, 230, 1},
		"carneiro":       {"la", "Lã", 24 * hourSeconds, 370, 2},
		"holandesa":      {"leite", "Leite", 12 * hourSeconds, 195, 1},
		"cavalo":         {"frete", "Vale de frete", 18 * hourSeconds, 400, 3},
		"egua":           {"frete", "Vale de frete", 16 * hourSeconds, 380, 3},
	}
}
