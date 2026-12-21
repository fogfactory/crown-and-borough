#!/usr/bin/env bash
# Online demo of the combat simulator: starts the local online stack (Firebase
# emulators and server, see scripts/league-server.sh), creates a started
# four-house game hosted by an observer and forges its state to the "sacrifice"
# scenario (cmd/server/demo_scenarios.go): a three-troop P1 army led by a noble
# faces a four-troop and a nine-troop P2 army on two free neighbours (the forge
# prints the cells). Sign in as P1, select the territory of the P1 army, click
# "Simulate" in its sheet, then try the orders `X A Y 1` / `X A Z 2` and the
# hypotheses (troops, nobles, attack and support modifiers).
#
#   scripts/simulator-demo.sh [--skip-web]
#
# The server is built with -tags demo: that build (never a production one)
# adds POST /demo/forge/{game}/{scenario}, which rewrites the state of a game.
# PORT (default 8080) is the server port. Stop with:
# scripts/league-server.sh stop, then docker compose -p crown-and-borough down.
set -euo pipefail

cd "$(dirname "$0")/.."

skip_web=0
for arg in "$@"; do
	case "$arg" in
	--skip-web) skip_web=1 ;;
	-h | --help)
		sed -n '2,16p' "$0"
		exit 0
		;;
	*)
		echo "unknown argument $arg" >&2
		exit 2
		;;
	esac
done

port="${PORT:-8080}"
auth_port="${AUTH_PORT:-9099}"
base="http://localhost:$port"
auth="http://127.0.0.1:$auth_port"
project=demo-crown-and-borough
key=fake-api-key

if [ "$skip_web" = 0 ]; then
	# The page talks to the emulator on this port, not the default one.
	(cd web && \
		VITE_FIREBASE_API_KEY="$key" \
		VITE_FIREBASE_AUTH_DOMAIN="$project.firebaseapp.com" \
		VITE_FIREBASE_PROJECT_ID="$project" \
		VITE_FIREBASE_APP_ID=fake-app-id \
		VITE_FIREBASE_AUTH_EMULATOR_HOST="127.0.0.1:$auth_port" \
		VITE_FIREBASE_FIRESTORE_EMULATOR_HOST="127.0.0.1:${FIRESTORE_PORT:-8081}" \
		npm run build >/dev/null)
fi
SERVER_TAGS=demo PORT="$port" AUTH_PORT="$auth_port" scripts/league-server.sh start

# request_link EMAIL CONTINUE_URL: asks the emulator for a sign-in link and
# prints it.
request_link() {
	curl -fsS -X POST "$auth/identitytoolkit.googleapis.com/v1/accounts:sendOobCode?key=$key" \
		-H 'Content-Type: application/json' \
		-d "$(jq -n --arg email "$1" --arg url "$2" \
			'{requestType: "EMAIL_SIGNIN", email: $email, continueUrl: $url, canHandleCodeInApp: true}')" >/dev/null
	curl -fsS "$auth/emulator/v1/projects/$project/oobCodes" |
		jq -r --arg email "$1" '[.oobCodes[] | select(.email == $email)] | last'
}

# sign_in EMAIL: prints an ID token.
sign_in() {
	local code
	code=$(request_link "$1" "$base/finish" | jq -r .oobCode)
	curl -fsS -X POST "$auth/identitytoolkit.googleapis.com/v1/accounts:signInWithEmailLink?key=$key" \
		-H 'Content-Type: application/json' \
		-d "$(jq -n --arg email "$1" --arg code "$code" '{email: $email, oobCode: $code}')" |
		jq -r .idToken
}

# api TOKEN METHOD PATH [BODY]
api() {
	curl -fsS -X "$2" "$base$3" -H "Authorization: Bearer $1" \
		-H 'Content-Type: application/json' ${4:+-d "$4"}
}

host=$(sign_in admin@mail.com)
api "$host" PUT /api/auth/me '{"displayName":"Observateur"}' >/dev/null
names=(Alice Bruno Clara Denis)
emails=(alice@mail.com bruno@mail.com clara@mail.com denis@mail.com)
tokens=()
for index in 0 1 2 3; do
	tokens+=("$(sign_in "${emails[$index]}")")
	api "${tokens[$index]}" PUT /api/auth/me "{\"displayName\":\"${names[$index]}\"}" >/dev/null
done

# The scenarios start from this seed.
game=$(api "$host" POST /api/games \
	'{"name":"Démo simulateur","seed":"crown-and-borough-dev","years":4,"spectate":true,"players":4}')
game_id=$(jq -r .id <<<"$game")
invite=$(jq -r .inviteCode <<<"$game")
for token in "${tokens[@]}"; do
	api "$token" POST "/api/games/$game_id/join" "{\"inviteCode\":\"$invite\"}" >/dev/null
done

curl -fsS -X POST "$base/demo/forge/$game_id/sacrifice"

# Which user holds which house (drawn when the last slot is taken).
houses=()
for index in 0 1 2 3; do
	houses+=("$(api "${tokens[$index]}" GET "/api/games/$game_id" | jq -r .currentPlayer)")
done

echo
cat <<EOT

simulator demo ready: game "Démo simulateur" ($game_id) on $base
  The game is in spring on the "sacrifice" situation (cells printed above).
  Sign in as the house that holds P1 and open the simulator from the sheet of
  a territory.
EOT
for index in 0 1 2 3; do
	link=$(request_link "${emails[$index]}" "$base/finish?redirect=/games/$game_id" | jq -r .oobLink |
		sed "s#^http://127.0.0.1:9099#$auth#")
	echo "  ${houses[$index]} (${names[$index]}, ${emails[$index]}):"
	echo "  $link"
done
echo "  Other links: $auth/emulator/v1/projects/$project/oobCodes"
