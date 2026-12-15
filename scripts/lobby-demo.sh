#!/usr/bin/env bash
# Online demo of the lobby: starts the local online stack (Firebase emulators
# and server, see scripts/league-server.sh), creates a four-house game where
# only two houses have arrived, and prints a sign-in link for the host, who
# sees the seed candidates (candidate maps) while the game waits for the
# others. Both houses have set arms preferences (the host through the lobby
# endpoint, Bruno with his join): open the lobby to see the picker pre-filled.
#
#   scripts/lobby-demo.sh [--skip-web]
#
# PORT (default 8080) is the server port. The host is admin@mail.com (the only
# account allowed to create games), the second house bruno@mail.com. Set
# COMPOSE_PROJECT_NAME, AUTH_PORT and FIRESTORE_PORT when another stack runs. Stop with: scripts/league-server.sh stop, then
# docker compose -p crown-and-borough down.
set -euo pipefail

cd "$(dirname "$0")/.."

skip_web=0
for arg in "$@"; do
	case "$arg" in
	--skip-web) skip_web=1 ;;
	-h | --help)
		sed -n '2,12p' "$0"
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
	VITE_FIREBASE_AUTH_EMULATOR_HOST="127.0.0.1:$auth_port" \
		VITE_FIREBASE_FIRESTORE_EMULATOR_HOST="127.0.0.1:${FIRESTORE_PORT:-8081}" \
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

alice=$(sign_in admin@mail.com)
bruno=$(sign_in bruno@mail.com)
api "$alice" PUT /api/auth/me '{"displayName":"Hôte"}' >/dev/null
api "$bruno" PUT /api/auth/me '{"displayName":"Bruno"}' >/dev/null

game=$(api "$alice" POST /api/games '{"name":"Démo du salon","years":4,"players":4}')
game_id=$(jq -r .id <<<"$game")
invite=$(jq -r .inviteCode <<<"$game")
# Bruno states his arms wishes while joining; the host's are saved afterwards.
api "$bruno" POST "/api/games/$game_id/join" \
	"$(jq -n --arg code "$invite" '{inviteCode: $code, armsPreferences: {tinctures: ["pers", "rose"], tincturesLast: ["gules"], charges: ["none"], chargesLast: ["bend"], chargeColor: "argent", meuble: "wolf", meubleColor: "argent"}}')" >/dev/null
api "$alice" PUT "/api/games/$game_id/arms-preferences" \
	'{"tinctures":["turquoise","sanguine"],"tincturesLast":["pers","rose"],"charges":["pall","canton"],"chargesLast":["fess"],"chargeColor":"rose","meuble":"unicorn","meubleColor":"or"}' >/dev/null

link=$(request_link admin@mail.com "$base/finish?redirect=/games/$game_id" | jq -r .oobLink |
	sed "s#^http://127.0.0.1:9099#$auth#")
cat <<EOF

lobby demo ready: game "Démo du salon" ($game_id) on $base
  Four houses expected, two arrived (the host and Bruno). Sign in as
  the host with this link (enter admin@mail.com if asked); the arms picker
  shows the host's saved wishes (turquoise field, pall in rose, an or unicorn):
  $link
  Other links: $auth/emulator/v1/projects/$project/oobCodes
EOF
