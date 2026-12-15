package api

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// heardRumors keeps what the viewer hears of the rumors of a report: the
// always-heard rumors (calamities, a killing) are told, while the hand rumors
// are drawn at random among the circulating ones, as many as the hearing says
// (the number of players, plus or minus a spread). The draw only depends on
// the viewer and the turn, so a report reads the same each time it is
// projected. The observer hears everything.
func heardRumors(rumors []engine.RumorReport, hearing engine.RumorHearing, viewer models.PlayerID, turn int) []engine.RumorReport {
	// A report written before the hearing existed (Count 0) tells everything.
	if viewer == models.SpectatorViewer || hearing.Count <= 0 {
		return slices.Clone(rumors)
	}
	var circulating []int
	for index, rumor := range rumors {
		if !rumor.AlwaysHeard() {
			circulating = append(circulating, index)
		}
	}
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(viewer))
	rng := rand.New(rand.NewPCG(hash.Sum64(), uint64(turn)))
	count := max(0, hearing.Count+rng.IntN(2*hearing.Spread+1)-hearing.Spread)
	rng.Shuffle(len(circulating), func(i, j int) { circulating[i], circulating[j] = circulating[j], circulating[i] })
	dropped := make(map[int]bool)
	if count < len(circulating) {
		for _, index := range circulating[count:] {
			dropped[index] = true
		}
	}
	heard := make([]engine.RumorReport, 0, len(rumors)-len(dropped))
	for index, rumor := range rumors {
		if !dropped[index] {
			heard = append(heard, rumor)
		}
	}
	return heard
}
