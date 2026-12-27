package api

import (
	"encoding/json"
	"net/http"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// simulationActionRequest is one hypothetical change, nobles given by code:
//   - kill (noble), optionally with alsoKill (a second noble dying with the
//     first) and garrison (a noble assumed on the capital of the claimed fiefs)
//     or noGarrison;
//   - marry or divorce (noble, other);
//   - claim (noble is the heir, other the target);
//   - rank (fief is the capital of the fief), restore (fief);
//   - crown (noble), bastard (noble), pope (noble), dethrone;
//   - conquer (noble conquers the fief);
//   - renounce_title (noble gives up its exiled or usurped title on the fief),
//     renounce_claim (noble is the heir);
//   - recruit (owner, optional sex), found_fief (noble, optional title).
type simulationActionRequest struct {
	Type  engine.SimulationActionKind `json:"type"`
	Noble models.NobleCode            `json:"noble"`
	Other models.NobleCode            `json:"other,omitempty"`
	Fief  models.TerritoryID          `json:"fief,omitempty"`
	Owner models.PlayerID             `json:"owner,omitempty"`
	Sex   models.Sex                  `json:"sex,omitempty"`
	Title models.FiefTitle            `json:"title,omitempty"`

	AlsoKill   models.NobleCode `json:"alsoKill,omitempty"`
	Garrison   models.NobleCode `json:"garrison,omitempty"`
	NoGarrison bool             `json:"noGarrison,omitempty"`
}

type victorySimulationRequest struct {
	Actions []simulationActionRequest `json:"actions"`
}

// VictoryReadingView is a player's score and victory status in one state.
type VictoryReadingView struct {
	Score   engine.ScoreBreakdown `json:"score"`
	Victory engine.PlayerVictory  `json:"victory"`
	Status  string                `json:"status"`
	Missing int                   `json:"missing"`
	// AtWinter marks a victory status that only comes at the next winter.
	AtWinter bool `json:"atWinter,omitempty"`
}

// SimulationWarningView flags an action that went through although the game
// would refuse it: Action counts from 1, Code names the case.
type SimulationWarningView struct {
	Action int              `json:"action"`
	Code   string           `json:"code"`
	Noble  models.NobleCode `json:"noble,omitempty"`
}

// VictorySimulationView compares every player's reading now and after the
// actions. State is the projected state, served like state.json so the client
// draws the hypothetical board without re-implementing any rule.
type VictorySimulationView struct {
	Current   map[models.PlayerID]VictoryReadingView `json:"current"`
	Projected map[models.PlayerID]VictoryReadingView `json:"projected"`
	State     StateView                              `json:"state"`
	Warnings  []SimulationWarningView                `json:"warnings"`
}

func readingViews(readings map[models.PlayerID]engine.VictoryReading) map[models.PlayerID]VictoryReadingView {
	views := make(map[models.PlayerID]VictoryReadingView, len(readings))
	for id, reading := range readings {
		views[id] = VictoryReadingView{Score: reading.Score, Victory: reading.Victory, Status: reading.Status, Missing: reading.Missing, AtWinter: reading.AtWinter}
	}
	return views
}

func (h *GamesHandler) simulateVictory(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	var request victorySimulationRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_simulation_request", err.Error())
		return
	}
	snapshot, err := h.store.State(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	viewerID, ok := snapshot.ViewerFor(actor)
	if !ok {
		writeAPIError(w, http.StatusForbidden, "not_member", "only a member of this game can simulate victory")
		return
	}
	actions := make([]engine.SimulationAction, 0, len(request.Actions))
	for _, action := range request.Actions {
		actions = append(actions, engine.SimulationAction{Kind: action.Type, Noble: action.Noble, Other: action.Other, Fief: action.Fief, Owner: action.Owner, Sex: action.Sex, Title: action.Title,
			AlsoKill: action.AlsoKill, Garrison: action.Garrison, NoGarrison: action.NoGarrison,
		})
	}
	simulation, err := engine.SimulateVictory(snapshot.State, h.balance, actions)
	if err != nil {
		writeAPIError(w, http.StatusUnprocessableEntity, "invalid_simulation", err.Error())
		return
	}
	warnings := make([]SimulationWarningView, 0, len(simulation.Warnings))
	for _, warning := range simulation.Warnings {
		warnings = append(warnings, SimulationWarningView{Action: warning.Action, Code: warning.Code, Noble: warning.Noble})
	}
	writeJSON(w, http.StatusOK, VictorySimulationView{
		Current:   readingViews(simulation.Current),
		Projected: readingViews(simulation.Projected),
		State:     projectStateForPlayer(simulation.State, viewerID, h.balance),
		Warnings:  warnings,
	})
}
