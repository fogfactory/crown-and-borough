package engine

import (
	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// OpenElection is one election the winter announces, read for a single viewer.
// The registry is frozen when the winter begins, so the list of elections is
// exact while the orders are being entered (specs/hiver.md, principle 4).
// Voices and Candidates are read on the winter snapshot: earlier winter stages
// (marriage, capture, excommunication) can still change them before the count.
//
// Required is the number of voices an absolute majority needs (0 for a
// relative majority). Voices is the viewer's own weight in the election.
// VoiceSources explains the viewer's voices.
//
// During the candidacy turn, Candidates are the viewer's nobles who may stand
// and Eligible the nobles of every player who may (public data). In winter the
// candidacies are declared and public: Eligible lists the declared candidates
// of the election (the only ones a vote can name) and Candidates those of the
// viewer; an election without any declared candidate is not offered.
type OpenElection struct {
	Kind         models.ElectionKind `json:"kind"`
	Region       models.RegionID     `json:"region,omitempty"`
	Seat         models.TerritoryID  `json:"seat,omitempty"`
	Required     int                 `json:"required,omitempty"`
	MinVotes     int                 `json:"minVotes,omitempty"`
	Voices       int                 `json:"voices"`
	VoiceSources []VoiceSource       `json:"voiceSources"`
	Candidates   []ElectionNoble     `json:"candidates"`
	Eligible     []ElectionNoble     `json:"eligible"`
}

// ElectionNoble is a potential candidate: code for the order, display name for
// the player.
type ElectionNoble struct {
	Code  models.NobleCode `json:"code"`
	Name  string           `json:"name"`
	Owner models.PlayerID  `json:"owner"`
}

// ForecastWinterElections returns the elections open when the winter begins,
// bishoprics by region identifier, then the conclave, then the royal election,
// with the viewer's own voices and its candidates. It returns nil outside winter
// (the candidacy turn included, which reads as the winter it precedes). It reads
// no order and no ballot: nothing private to another player leaks.
func ForecastWinterElections(state *models.GameState, balance assetgen.Balance, viewer models.PlayerID) []OpenElection {
	if state == nil || state.Phase() == models.TurnPhaseRegular {
		return nil
	}
	ctx := newResolutionContext(state, balance)
	ctx.openElections()
	candidacyTurn := state.Phase() == models.TurnPhaseCandidacy
	open := make([]OpenElection, 0, len(ctx.elections))
	for _, election := range ctx.elections {
		declared := ctx.declaredCandidates(election)
		announced := OpenElection{
			Kind:         election.key.kind,
			Region:       election.key.region,
			Seat:         election.seat,
			MinVotes:     election.minVotes,
			VoiceSources: []VoiceSource{},
			Candidates:   []ElectionNoble{},
			Eligible:     []ElectionNoble{},
		}
		for _, source := range ctx.electionVoiceSources(election)[viewer] {
			announced.VoiceSources = append(announced.VoiceSources, source)
			announced.Voices += source.Votes
		}
		if election.absolute {
			announced.Required = election.denominator/2 + 1
		}
		for i := range ctx.state.Nobles {
			noble := &ctx.state.Nobles[i]
			if election.eligible(noble) != "" || !candidacyTurn && !declared[noble.ID] {
				continue
			}
			entry := ElectionNoble{Code: models.NobleCode(noble.Code), Name: ctx.state.NobleDisplayName(*noble), Owner: noble.OwnerID}
			announced.Eligible = append(announced.Eligible, entry)
			if noble.OwnerID == viewer {
				announced.Candidates = append(announced.Candidates, entry)
			}
		}
		if !candidacyTurn && len(announced.Eligible) == 0 {
			continue
		}
		open = append(open, announced)
	}
	return open
}

// declaredCandidates is the set of the nobles who declared a candidacy in the
// election during the candidacy turn.
func (ctx *resolutionContext) declaredCandidates(open *election) map[models.NobleID]bool {
	declared := map[models.NobleID]bool{}
	for _, candidacy := range ctx.state.Candidacies {
		if candidacy.Kind == open.key.kind && candidacy.Region == open.key.region {
			declared[candidacy.NobleID] = true
		}
	}
	return declared
}

// WinterVoices returns, for every player, the voices they hold in all the
// elections open when the winter begins. Like ForecastWinterElections it reads
// the state only, and returns nil outside winter and the candidacy turn.
func WinterVoices(state *models.GameState, balance assetgen.Balance) map[models.PlayerID]int {
	if state == nil || state.Phase() == models.TurnPhaseRegular {
		return nil
	}
	ctx := newResolutionContext(state, balance)
	ctx.openElections()
	voices := map[models.PlayerID]int{}
	for _, election := range ctx.elections {
		for playerID, sources := range ctx.electionVoiceSources(election) {
			for _, source := range sources {
				voices[playerID] += source.Votes
			}
		}
	}
	return voices
}
