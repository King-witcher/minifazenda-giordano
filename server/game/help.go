package farm

import (
	"time"

	"terreno/farm/server/game/progression"
)

// HelpLedger registra o XP recebido em visitas no dia corrente.
// O limite é fixado na primeira ação do dia para não crescer a cada nível ganho.
type HelpLedger struct {
	Day   string `json:"day"`
	XP    int    `json:"xp"`
	Limit int    `json:"limit"`
}

const minimumHelpXP = 40

// O dia da ajuda vira à meia-noite de Brasília, como as estações.
var brasilia = time.FixedZone("BRT", -3*60*60)

// O visitante pode ganhar até meio nível por dia.
func (f *Farm) helpToday(now time.Time) HelpLedger {
	day := now.In(brasilia).Format(time.DateOnly)
	if f.Help.Day == day {
		return f.Help
	}
	cost := progression.XPToAdvance(min(f.level(), maxLevel-1))
	return HelpLedger{Day: day, Limit: max(minimumHelpXP, cost/2)}
}

// RefreshHelp abre o registro do dia.
func (f *Farm) RefreshHelp(now time.Time) { f.Help = f.helpToday(now) }

// AwardHelp credita ao visitante o XP que ainda cabe no dia e devolve o valor pago.
func (f *Farm) AwardHelp(xp int, now time.Time) int {
	f.RefreshHelp(now)
	gain := min(xp, max(0, f.Help.Limit-f.Help.XP))
	f.Help.XP += gain
	f.AwardXP(gain)
	return gain
}
