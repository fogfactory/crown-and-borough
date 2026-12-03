#!/usr/bin/env bash
# Online demo of the observer "view as a house" switch: starts the local online
# stack (Firebase emulators and server, see scripts/league-server.sh), creates
# a two-house game hosted by an observer, has Bruno write privately to Alice,
# and prints a sign-in link for the observer (admin@mail.com) to try the
# "Vue" bar (read-only view of a house, then acting as it).
#
#   scripts/view-as-demo.sh [--skip-web]
#
# PORT (default 8080) is the server port. Stop with:
# scripts/league-server.sh stop, then docker compose -p crown-and-borough down.
set -euo pipefail

cd "$(dirname "$0")/.."

skip_web=0
for arg in "$@"; do
	case "$arg" in
	--skip-web) skip_web=1 ;;
	-h | --help)
		sed -n '2,10p' "$0"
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
	'{"name":"Démo vue par maison","seed":"chat-demo","years":4,"spectate":true,"players":2}')
game_id=$(jq -r .id <<<"$game")
invite=$(jq -r .inviteCode <<<"$game")
api "$alice" POST "/api/games/$game_id/join" "{\"inviteCode\":\"$invite\"}" >/dev/null
api "$bruno" POST "/api/games/$game_id/join" "{\"inviteCode\":\"$invite\"}" >/dev/null
# The houses are drawn when the last slot is taken.
alice_house=$(api "$alice" GET "/api/games/$game_id" | jq -r .currentPlayer)

api "$bruno" POST "/api/games/$game_id/messages" \
	"$(jq -n --arg channel "$alice_house" '{channel: $channel, body: "Message privé de Bruno : retirez-vous avant l été."}')" >/dev/null

link=$(request_link admin@mail.com "$base/finish?redirect=/games/$game_id" | jq -r .oobLink | sed "s#127.0.0.1:9099#127.0.0.1:$auth_port#")
cat <<EOF

view-as demo ready: game "Démo vue par maison" ($game_id) on $base
  Sign in as the observer with this link (enter admin@mail.com if asked), then
  pick a house in the "Vue" bar:
  $link
EOF
