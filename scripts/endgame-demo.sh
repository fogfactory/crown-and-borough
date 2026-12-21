#!/usr/bin/env bash
# Demo of the end-of-game chronicle: starts the hotseat server on a finished
# four-house game of eight years and opens the chronicle on its Ranking,
# Chronicle (awards and timeline), Houses (statistics and charts) and Lineage
# tabs.
#
#   scripts/endgame-demo.sh [--plain] [--skip-web]
#
# By default the demo server (-tags demo, scenario `endgame` of
# cmd/server/demo_endgame*.go) plays the whole game before it listens, in about
# a second: the houses submit their orders turn after turn and the engine
# resolves them, so the reports are the engine's own. Between two turns the
# script only sets the scene (a church, extra nobles, cards, stocks, the ground
# of the fiefs, the fields of the staged battles): fief foundations,
# annexations and conquests, marriages (one dissolved, a head alliance, an
# influence marriage), a bastard, dignities, a claim, bishop, king and papal
# elections, hostages held and ceded, sacrifices and slaughters, plague and
# famine, assassinations and the execution of a commissioner. The score of the
# houses comes from titles, an influence marriage and hostages, and the allied
# houses of P1 and P2 win together; a few villages are founded by prosperity and
# every kind of highlight and award appears (the elimination of a house
# excepted). Set ENDGAME_VERBOSE=1 to see what the engine refused along the way.
#
# --plain starts the production server instead and plays the default game of
# ten years through the API: every free noble sends its army at the weakest
# neighbouring territory it can beat (no orders in winter) and the houses marry
# once, which gives a chronicle of battles, calamities and one marriage.
#
# PORT (default 8080) is the server port; SEED (default endgame-demo) picks the
# map and so the story (the rich game is scripted for the default seed). The
# script prints the score of each house, the winners, the highlights and the
# awards the game gave. Stop the server with the pid in tmp/demo-server.pid.
set -euo pipefail

cd "$(dirname "$0")/.."

skip_web=0
plain=0
for arg in "$@"; do
	case "$arg" in
	--skip-web) skip_web=1 ;;
	--plain) plain=1 ;;
	-h | --help)
		sed -n '2,31p' "$0"
		exit 0
		;;
	*)
		echo "unknown argument $arg" >&2
		exit 2
		;;
	esac
done

port="${PORT:-8080}"
mkdir -p tmp bin

if [ "$skip_web" = 0 ]; then
	make web-build-hotseat >/dev/null
fi
if [ "$plain" = 1 ]; then
	binary=bin/server
	go build -o "$binary" ./cmd/server
else
	binary=bin/server-demo
	go build -tags demo -o "$binary" ./cmd/server
	export DEMO_SCENARIO=endgame
fi

pidfile=tmp/demo-server.pid
if [ -f "$pidfile" ] && kill -0 "$(cat "$pidfile")" 2>/dev/null; then
	kill "$(cat "$pidfile")"
	sleep 1
fi

SEED="${SEED:-endgame-demo}" ONLINE_DEV_MODE=true RATE_LIMIT_REQUESTS=0 PORT="$port" nohup "./$binary" >tmp/demo-server.log 2>&1 &
echo $! >"$pidfile"
for _ in $(seq 1 300); do
	if ! kill -0 "$(cat "$pidfile")" 2>/dev/null; then
		echo "the server exited (port $port busy?); see tmp/demo-server.log" >&2
		tail -5 tmp/demo-server.log >&2
		exit 1
	fi
	if curl -fs "http://localhost:$port/healthz" >/dev/null 2>&1; then
		break
	fi
	sleep 0.2
done

python3 -I - "http://localhost:$port" "$plain" <<'PY'
import json
import sys
import urllib.error
import urllib.request
from collections import Counter

base = sys.argv[1]
plain = sys.argv[2] == "1"


def call(method, path, player, body=None):
    request = urllib.request.Request(
        f"{base}/api/games{path}?player={player}",
        method=method,
        data=None if body is None else json.dumps(body).encode(),
        headers={"content-type": "application/json"},
    )
    try:
        with urllib.request.urlopen(request) as response:
            return json.load(response)
    except urllib.error.HTTPError as error:
        raise RuntimeError(f"{method} {path} as {player}: {error.read().decode()}") from None


game = call("GET", "", "P1")[0]["id"]
territories = {t["id"]: t for t in call("GET", f"/{game}/map", "P1")["territories"]}
players = [p["id"] for p in call("GET", f"/{game}/state", "P1")["players"]]


def chains_for(player, state):
    """One attack per army: the weakest neighbour the army beats, led by a free noble."""
    held = {t["id"]: t for t in state["territories"]}
    nobles = [n for n in state["nobles"] if n["owner"] == player and n["status"] == "free"]
    chains = []
    for here in held.values():
        army = here.get("army")
        if not army or army["owner"] != player or not nobles:
            continue
        options = []
        for border in territories[here["id"]]["borders"]:
            if border["kind"] != "none" or border["id"] not in held:
                continue
            target = held[border["id"]]
            if target["owner"] == player:
                continue
            defence = target["army"]["size"] if target.get("army") else 0
            if defence < army["size"]:
                options.append((defence, border["id"]))
        if options:
            code = nobles.pop(0)["code"]
            chains.append({"noble": code, "text": f"{code}\n{here['id']} A {min(options)[1]}"})
    return chains


def weddings(state):
    """In the first winter the houses are paired two by two and each pair marries a man of
    one to a woman of the other; both houses write the order, as the rules want."""
    if state["season"] != "winter" or state["turn"] > 4:
        return {}
    free = [n for n in state["nobles"] if n["status"] == "free"]
    orders = {}
    for first, second in zip(players[::2], players[1::2]):
        men = [n["code"] for n in free if n["owner"] == first and n.get("sex") == "male"]
        women = [n["code"] for n in free if n["owner"] == second and n.get("sex") == "female"]
        if men and women:
            orders[first] = f"M N {men[0]} {women[0]}"
            orders[second] = f"M N {women[0]} {men[0]}"
    return orders


while plain:
    state = call("GET", f"/{game}/state", "P1")
    if state["finished"]:
        break
    wedding = weddings(state)
    for player in players:
        view = call("GET", f"/{game}/state", player)
        chains = [] if view["season"] == "winter" else chains_for(player, view)
        orders = {"chains": chains, "winter": [], "special": []}
        if player in wedding:
            orders["winter"] = [{"lines": wedding[player]}]
        try:
            call("POST", f"/{game}/orders", player, orders)
        except RuntimeError as error:
            print(f"orders of {player} refused, sealing none: {error}", file=sys.stderr)
            call("POST", f"/{game}/orders", player, {"chains": [], "winter": [], "special": []})
    # Every house sealed: the turn resolves by itself; force it if one is missing.
    after = call("GET", f"/{game}/state", "P1")
    if after["turn"] == state["turn"] and not after["finished"]:
        call("POST", f"/{game}/resolve", "P1")

chronicle = call("GET", f"/{game}/chronicle", "P1")
state = call("GET", f"/{game}/state", "P1")
print(f"game finished after {len(chronicle['turns'])} reports")
print("final scores (titles + alliance + hostages + ally = total):")
for player, score in sorted(state.get("scores", {}).items()):
    partner = state.get("victory", {}).get("players", {}).get(player, {}).get("partner")
    print(
        f"  {player}: {score['titles']} + {score['alliance']} + {score['hostages']} + {score['ally']} = {score['total']}"
        + (f" (allied with {partner})" if partner else "")
    )
print("winners:", state.get("winners"), "minor winner:", state.get("minorWinner"))
kinds = Counter(h["kind"] for h in chronicle["highlights"])
print("highlights:", dict(kinds))
print("calamities:", dict(Counter(h["data"]["cardKind"] for h in chronicle["highlights"] if h["kind"] == "calamity")))
print("villages by prosperity:", dict(Counter(h["data"]["reason"] for h in chronicle["highlights"] if h["kind"] == "prosperity")))
print("awards:", [a["kind"] for a in chronicle["awards"]])
PY

echo "open http://localhost:$port: the chronicle of the finished game opens by itself"
