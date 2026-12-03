#!/usr/bin/env bash
# Online demo of the turn rhythm: starts the local online stack (Firebase
# emulators and server, see scripts/league-server.sh), creates a started
# two-house game with a sliding rhythm of one hour per turn (the minimum), and
# has Bruno seal his orders and Alice save a sketch, so the deadline, its
# countdown and the three statuses can be seen.
#
#   scripts/rhythm-demo.sh [--skip-web] [--soon[=SECONDS]]
#
# --soon moves the deadline to SECONDS from now (default 120) in the Firestore
# emulator, to watch the whole cycle: the countdown, then the automatic
# resolution engaged, then the new turn (the server resolves due turns every 30
# seconds and when the game is read).
#
# PORT (default 8080) is the server port. At the end it prints a sign-in link
# for Alice (alice@mail.com); Bruno is bruno@mail.com. Stop with:
# scripts/league-server.sh stop, then docker compose -p crown-and-borough down.
set -euo pipefail

cd "$(dirname "$0")/.."

skip_web=0
soon=0
for arg in "$@"; do
	case "$arg" in
	--skip-web) skip_web=1 ;;
	--soon) soon=120 ;;
	--soon=*) soon="${arg#--soon=}" ;;
	-h | --help)
		sed -n '2,17p' "$0"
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
firestore_port="${FIRESTORE_PORT:-8081}"
base="http://localhost:$port"
auth="http://127.0.0.1:$auth_port"
project=demo-crown-and-borough
key=fake-api-key

if [ "$skip_web" = 0 ]; then
	make web-build >/dev/null
fi
PORT="$port" AUTH_PORT="$auth_port" scripts/league-server.sh start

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
alice=$(sign_in alice@mail.com)
bruno=$(sign_in bruno@mail.com)
api "$host" PUT /api/auth/me '{"displayName":"Observateur"}' >/dev/null
api "$alice" PUT /api/auth/me '{"displayName":"Alice"}' >/dev/null
api "$bruno" PUT /api/auth/me '{"displayName":"Bruno"}' >/dev/null

game=$(api "$host" POST /api/games \
	'{"name":"Démo du rythme","seed":"rhythm-demo","years":4,"spectate":true,"players":2,"rhythm":{"mode":"sliding","maxHours":1}}')
game_id=$(jq -r .id <<<"$game")
invite=$(jq -r .inviteCode <<<"$game")
api "$alice" POST "/api/games/$game_id/join" "{\"inviteCode\":\"$invite\"}" >/dev/null
api "$bruno" POST "/api/games/$game_id/join" "{\"inviteCode\":\"$invite\"}" >/dev/null

empty='"chains":[],"winter":[],"special":[]'
api "$alice" POST "/api/games/$game_id/orders" "{$empty,\"status\":\"draft\"}" >/dev/null
api "$bruno" POST "/api/games/$game_id/orders" "{$empty,\"status\":\"submitted\"}" >/dev/null

if [ "$soon" != 0 ]; then
	deadline=$(date -u -d "+$soon seconds" +%Y-%m-%dT%H:%M:%SZ)
	curl -fsS -X PATCH \
		"http://127.0.0.1:$firestore_port/v1/projects/$project/databases/(default)/documents/games/$game_id?updateMask.fieldPaths=deadlineAt" \
		-H 'Authorization: Bearer owner' -H 'Content-Type: application/json' \
		-d "$(jq -n --arg at "$deadline" '{fields: {deadlineAt: {timestampValue: $at}}}')" >/dev/null
fi

note=""
[ "$soon" != 0 ] && note=" (the first deadline is moved to ${soon}s from now)"
link=$(request_link alice@mail.com "$base/finish?redirect=/games/$game_id" | jq -r .oobLink)
cat <<EOF

rhythm demo ready: game "Démo du rythme" ($game_id) on $base
  Each turn lasts at most one hour$note.
  Alice has saved a sketch (Esquissé), Bruno has sealed his orders (Scellé):
  at the deadline Alice's sketch is sealed and the turn resolves by itself.
  Sign in as Alice with this link (enter alice@mail.com if asked):
  $link
  Other links: $auth/emulator/v1/projects/$project/oobCodes
EOF
