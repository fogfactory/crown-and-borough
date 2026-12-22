# Instructions for AI agents

## Branch workflow

- `main` is the protected release branch and the default target: every
  non-breaking change (feature, fix, UX, docs, maintenance) goes there and is
  deployed quickly without breaking running games.
- `develop` is the protected integration branch for breaking changes that
  existing games cannot absorb; it is never deployed directly. The GitHub issue
  label (`main` or `develop`) tells which one to target; without it, use `main`.
- Branch names are free. A breaking change (`!` or `BREAKING CHANGE:` footer)
  must not target `main`.
- Never push directly to `main` or `develop`. Use a pull request and preserve
  the repository's required review and CI checks.
- Pull request titles must use `type(scope): description`. Use `fix` for
  release-worthy patches, `feat` for minor releases, and `!` or a `BREAKING
  CHANGE` footer for major releases. Maintenance-only commits do not create a
  release unless their type is included in the release changelog.
- Normal pull requests must be squash-merged with the pull request title kept
  as the commit subject; promotions from `develop` to `main` and the
  synchronization exception use merge commits so release-please can see the
  individual Conventional Commits.
- Do not create production tags manually. release-please creates the SemVer
  tag and GitHub release after its release pull request is merged.
- `main` is synchronized back into `develop` by automation. Do not create a
  second synchronization pull request; resolve the generated one (branch `chore/sync-main-into-develop`) if it has a
  conflict.

## Forged game states (demo)

`scripts/demo.sh [scenario] [--fg] [--skip-web]` (or `make run-demo
SCENARIO=...`) starts the hotseat server on a forged game state, to try a
feature without playing the turns that lead to it. Scenarios (`winter`,
`action`) live in `cmd/server/demo_scenarios.go`, compiled only with `-tags
demo`: add or adapt one there when a feature needs a particular situation.

The economy and supply layers are tried with these scenarios: `occupation` (a P2
army and noble occupy a village of a P1 fief that holds stock: the occupant eats
it and earns the occupation income, the rent is lost), `grid-cut` (a P1
marquisate with a depot, villages and a mill, split in two supply grids by a P2
army, with a P1 army reaching only one part and a transfer order crossing a P3
army: select the capital, then the village printed at start as the transfer
destination, to see the interception), `grid-wide` (a duchy and a county of P1
facing a marquisate of P2: active and inactive links, cuts, supply lines in the
three states, secondary lines, the legend), `mills` (an uncontrolled mill with
stock taken by a four-troop army) and `winter-grid` (winter with a capital
grid, a depot, villages, a mill, a cut-off castle and an isolated village: try
`C C SVT`, `R T BCH`, `C C BCH` and hover the lines of the order sheet).
Scenarios pick their cells on the map at forge time, by role (the P1 capital,
the free cell next to it, the village beyond...), and fail with an explicit
error when the map has no such shape: no scenario hard-codes a territory
trigram.

The `sacrifice` scenario faces a three-troop P1 army led by a noble with two
P2 armies (four and nine troops): `X A Y n` tries the stake of an attack (the
start prints the cells).

The `slaughter` scenario is the `sacrifice` one with Slaughter cards in P1's
hand: the printed cells give the attack on the four-troop army (Y) and the one
on the nine-troop army (Z), to try `X A Y 1` and `X A Z` with and without
`P BO X Y` or `P BO X Z` (twice for two cards).

The `lake-crossing` scenario is the `action` one with a P1 army and noble on a
free territory whose lake border leads to another free territory (the start
prints the cells and the order, `L M H`): the maneuver overlay draws footprints,
then a boat over the lake, then footprints; with a P1 supporter army and an
attack of the supported army (the printed `S L` and `L A T` orders), the
total shield of the supported army is struck through.

The `rumors` scenario is the `action` one with bonus cards, a noble card and
dignity cards in every house's hand: end the turn (seal the orders of the four
houses) and read the "On dit au marché…" box of the report as each house: each
hears about as many hand rumors as there are houses, the calamity one always.

The `gift` scenario is the `action` one where P1, P2 and P3 each hold a full
hand of three cards (two bonus cards and one noble-deck card) and every house
holds two embassy tokens: the start prints the card codes of each hand and the
orders to type, `G BT P2` (P1), `G RA P3` (P2) and `G EM P1` (P3) for the
circular gift that keeps every hand full, or `G ZZA P2` to give a noble-deck
card; a second gift in the same turn or a card not held is refused.

The `finished` scenario starts a game already won by P1 on its duration (two
vacant baronies, the calendar past the last winter): the chronicle of the realm
opens by itself with P1 crowned and the other houses ranked, and the finished
strip (hotseat) or the "Chronique" header button reopens it.

The `troop-cap` scenario starts a winter with P1 far above its troop cap: the
marked troops appear on the map, the sheet shows the `troops/cap` counter and
`D T XXX` dismisses a troop.

`scripts/winter-report-demo.sh` plays the winter of the `winter` scenario up to
P1's orders, to read the winter turn report (one block per house).

The chat only exists online: `scripts/chat-demo.sh` starts the local online
stack (Firebase emulators and server), creates a two-house game where one
house writes to the other, and prints a sign-in link for the reader.

The observer's "view as a house" switch is demonstrated by
`scripts/view-as-demo.sh`: it starts the same stack, creates a started two-house
game hosted by an observer and prints a sign-in link for admin@mail.com, who
picks a house in the "Vue" bar.

The turn rhythm is demonstrated by `scripts/rhythm-demo.sh [--soon[=SECONDS]]`:
it starts the same stack, creates a started two-house game with a sliding
rhythm (one hour per turn), saves a sketch for one house and seals the orders of
the other, and prints a sign-in link; `--soon` moves the deadline a couple of
minutes ahead to watch the countdown, the automatic resolution and the new turn.

The end-of-game chronicle is demonstrated by `scripts/endgame-demo.sh
[--plain] [--skip-web]`: it starts a `-tags demo` hotseat server whose `endgame`
scenario (`cmd/server/demo_endgame*.go`) plays a whole eight-year game of four
houses before the server listens, in about a second: the houses submit their
orders turn after turn and the engine resolves them, so the reports are the
engine's own; between two turns the director only sets the scene (a church,
extra nobles, cards, stocks, the ground of fiefs and the fields of staged
battles). The game holds fief foundations, annexations and rank changes, a
conquered fief, marriages (one dissolved by the pope, a remarriage, a head
alliance of P1 and P2, an influence marriage between P2 and P4), a bastard,
dignities, a claim, bishop, king and papal elections (the pope is murdered),
hostages taken, held and ceded, sacrifices and slaughters, a seigneurial tax, plague, famine and
bad weather, two assassinations and the execution of a commissioner, and a few
villages founded by prosperity (the stocks are kept low before a winter; no
village is raised a level). It ends on the duration with the allied houses of P1
and P2 winning together and P4 minor winner, the score of the houses made of
titles, the influence marriage (`alliance`) and hostages held (`hostages`), so
the chronicle opens by itself on the ranking with every kind of highlight (the
elimination of a house excepted) and every award, on its tabs (ranking, awards
and timeline, houses charts and statistics, lineage). The script prints the score
breakdown of each house, the winners and the highlight counts. The script names the cells of the default seed `endgame-demo`, which the
scenario requires. `ENDGAME_VERBOSE=1` prints what the engine refused along the way, and
`go test -tags demo ./cmd/server -run TestEndgameScenario` checks the winners, the
score sources, the prosperity bound and the kinds and awards. `--plain` plays instead the default ten-year game of the production
server through the API, each house sending its nobles' armies at the weakest
neighbour and marrying once: a timeline of battles, calamities and one marriage.

The call to candidacies (online) is demonstrated by `scripts/candidacy-demo.sh`:
it starts the same stack with a `-tags demo` server, creates a started four-house
game hosted by an observer, forges it to the `election` scenario through the
demo-only `POST /demo/forge/{game}/{scenario}` route (any scenario of
`cmd/server/demo_scenarios.go` works on an online game this way) and prints a
sign-in link per house: P1 and P2 can stand and are awaited, P3 and P4 have
nothing to seal.

The lobby (seed candidates, map format, arms wishes) is demonstrated by
`scripts/lobby-demo.sh`: it starts the same stack, creates a four-house game
where two houses have arrived, both with saved arms preferences (ranked and not-selected tinctures and
charges, the rest indifferent, a charge colour, a meuble and its colour), and
prints a sign-in link for the host, whose arms picker is pre-filled and previews the first wish.

The admin repair interface (`/admin`) is demonstrated by
`scripts/admin-demo.sh`: it starts the same stack, creates a started two-house
game, gives the `admin` claim to admin@mail.com and prints a sign-in link that
opens the screen. Set `COMPOSE_PROJECT_NAME` and the `*_PORT` variables when
another stack is already running.

The combat simulator is demonstrated by `scripts/simulator-demo.sh`: it starts
the same stack with a `-tags demo` server, creates a started four-house game
hosted by an observer, forges it to the `sacrifice` scenario and prints a
sign-in link per house; select the cell of the P1 army, click "Simulate" in its
sheet, type orders (`X A Y 1`), card lines (`P BO X Y`) and set hypotheses.

The Discord webhook of a game is demonstrated by `scripts/discord-demo.sh`: it
starts the same stack with a `-tags demo` server that hands the announcements to
a local receiver instead of discord.com (the URL validation stays the
production one), configures a webhook, triggers a test, a public room message
and a new turn, prints what the receiver got, and prints a sign-in link for the
host.

## Commits and pushes

When the user asks to commit and push:

- Commit and push the current work.
- Add to the commit log a short description of what was done.

## Model routing (Claude Code)

The goal is cost efficiency: run each task on the cheapest model that can do it
well. Claude Code cannot downgrade the top-level model mid-session, so routing
happens by **delegating to the model-pinned subagents** in `.claude/agents/`.
The top-level model is set by `opusplan` (Opus in plan mode, Sonnet otherwise);
it reads the request and dispatches to the right agent below.

When in doubt, **route down**: pick the cheaper tier and escalate only if the
subagent reports it is blocked or returns an insufficient result.

Pick by task, cheapest first:

| Task | Model | Subagent |
|------|-------|----------|
| Run tests, builds, linters, make targets, scripts (no source edits) | Haiku | `runner` |
| Simple, localized fix — one file or one layer, change and location already clear | Haiku | `fixer` |
| Real implementation crossing several layers (engine/api/db/front) or non-trivial logic | Sonnet | `implementer` |
| Focused analysis or plan on a single axis — a precise technical point **OR** a game-design point | Sonnet | `analyst` |
| Broad or cross-cutting plan spanning technical **AND** game-design concerns | Opus | `planner` |

Two shortcuts override the table:

- A truly trivial, obvious edit the orchestrator can make in one shot: do it
  directly, no subagent — spawning would cost more than the edit.
- If a `fixer` or `analyst` task turns out bigger than it looked, stop and
  re-dispatch to `implementer` or `planner` rather than pushing the cheaper
  model past its depth.
