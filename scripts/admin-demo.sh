#!/usr/bin/env bash
# Online demo of the admin repair interface: starts the local online stack
# (Firebase emulators and server, see scripts/league-server.sh), creates a
# two-house game, gives the `admin` claim to admin@mail.com and prints a
# sign-in link that opens /admin.
#
#   scripts/admin-demo.sh [--skip-web]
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
	# The page talks to the emulator on this port, not the default one.
	(cd web && VITE_FIREBASE_AUTH_EMULATOR_HOST="127.0.0.1:$auth_port" npm run build >/dev/null)
fi
PORT="$port" AUTH_PORT="$auth_port" scripts/league-server.sh start

request_link() {
	curl -fsS -X POST "$auth/identitytoolkit.googleapis.com/v1/accounts:sendOobCode?key=$key" \
		-H 'Content-Type: application/json' \
		-d "$(jq -n --arg email "$1" --arg url "$2" \
			'{requestType: "EMAIL_SIGNIN", email: $email, continueUrl: $url, canHandleCodeInApp: true}')" >/dev/null
	curl -fsS "$auth/emulator/v1/projects/$project/oobCodes" |
		jq -r --arg email "$1" '[.oobCodes[] | select(.email == $email)] | last'
}

# sign_in EMAIL: prints "idToken localId".
sign_in() {
	local code
	code=$(request_link "$1" "$base/finish" | jq -r .oobCode)
	curl -fsS -X POST "$auth/identitytoolkit.googleapis.com/v1/accounts:signInWithEmailLink?key=$key" \
		-H 'Content-Type: application/json' \
		-d "$(jq -n --arg email "$1" --arg code "$code" '{email: $email, oobCode: $code}')" |
		jq -r '[.idToken, .localId] | join(" ")'
}

api() {
	curl -fsS -X "$2" "$base$3" -H "Authorization: Bearer $1" \
		-H 'Content-Type: application/json' ${4:+-d "$4"}
}

read -r _ admin_uid <<<"$(sign_in admin@mail.com)"
# The emulator accepts the owner token to set custom claims.
curl -fsS -X POST "$auth/identitytoolkit.googleapis.com/v1/projects/$project/accounts:update" \
	-H 'Authorization: Bearer owner' -H 'Content-Type: application/json' \
	-d "$(jq -n --arg uid "$admin_uid" '{localId: $uid, customAttributes: "{\"admin\":true,\"game_creator\":true}"}')" >/dev/null
# A new token carries the claim.
read -r host _ <<<"$(sign_in admin@mail.com)"
read -r alice _ <<<"$(sign_in alice@mail.com)"
api "$host" PUT /api/auth/me '{"displayName":"Admin"}' >/dev/null
api "$alice" PUT /api/auth/me '{"displayName":"Alice"}' >/dev/null

game=$(api "$host" POST /api/games \
	'{"name":"Démo admin","seed":"admin-demo","years":4,"players":2}')
game_id=$(jq -r .id <<<"$game")
invite=$(jq -r .inviteCode <<<"$game")
api "$alice" POST "/api/games/$game_id/join" "{\"inviteCode\":\"$invite\"}" >/dev/null

# The emulator names its own port in the link; the host reaches it on $auth_port.
link=$(request_link admin@mail.com "$base/finish?redirect=/admin" | jq -r .oobLink | sed "s#127.0.0.1:9099#127.0.0.1:$auth_port#")
cat <<EOT

admin demo ready: game "Démo admin" ($game_id) on $base
  Sign in as the admin (admin@mail.com, with the claim) with this link; enter
  that email if asked, then paste the game id above in the admin screen:
  $link
EOT
