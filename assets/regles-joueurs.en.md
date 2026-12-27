# Game Rules — Crown & Borough

> Ambitious families, a land to conquer, history to write. Negotiate, betray,
> scheme for titles and honors. Beware of daggers hidden in the thickets and
> of alliances of convenience: politics can be a bigger gamble than force of
> arms.

Crown & Borough is a turn-based medieval strategy game played on a map of
territories. Each turn, players negotiate as needed in the game chat —
promises, threats, alliances — then write their orders in secret, to help or
strike allies and enemies alike. Everything is then resolved **at the same
time**, season after season.

---

<a id="rules-essentials"></a>

## Everything you need to win

![The map and the command post in spring](/rules/en/overview.webp)

- **You win with titles.** Each fief, the crown and the papacy is worth
  1 influence point; territories, armies and gold only serve to found and
  hold them.
- **End of the game.** It stops when a player or an allied couple meets the
  victory conditions, otherwise after the number of years set when the game
  was created.
- **Your nobles give the orders.** Each noble passes their orders to one army
  per season: more nobles, more possibilities.
- **Troops are limited, and diplomacy is not optional.** The food cost doubles
  with every extra troop, an army cut off from its supply goes famished, and the
  number of troops a house can keep is capped: force alone is not enough.
- **Three seasons of movement, one of management.** Spring, summer and
  autumn: you move and fight. Winter: you build, found, marry and elect.
- **Marriage opens a victory for two.** A head marriage joins two houses,
  which win together.

---

## 1. The world and the seasons

<a id="rules-map"></a>

### Reading the map

![Terrains and borders of the map](/rules/en/map-reading.webp)

*Plain (TPR, VLP), forest (ORM), hill (VAV, RVN), mountain (MDL, MOT), swamp (LSA). Dotted lines are plain borders. Dense reeds between PRA and VLP: dense marsh; a lake between TPR and CIR; a chain of peaks between CIR and GPM: mountains.*

- **A territory** bears the name of a town and a three-letter code, its
  trigram (`ROS`, `BOI`…), which orders use.
- **Terrain** is read from the symbols drawn on the territory: grass tufts for
  **plain**, trees for **forest**, arcs for **hill**, peaks for **mountain**,
  reeds for **swamp**. It feeds the army standing there (section 4).
- **A dotted border** is a **plain border**: attack, support and maneuver cross
  it, one territory at most per season, whatever the terrain.
- **A border decorated with icons** limits what crosses it: **dense marsh**
  (tight reeds), **lake** or **mountains** (chain of peaks). The table in
  ["Borders"](#rules-borders) (section 3) gives the details.

<a id="rules-regions"></a>

### The regions

The map is divided into **regions** of comparable size, one more than there are
players. Each region has a **seat**, a neutral village far from the starting
capitals, whose name it takes: it is also a **bishopric**. A territory belongs
to exactly one region, fief or not.

- Calamities and bonus cards strike or affect a whole region
  ([section 10](#rules-calamities)).
- Bishops are elected region by region ([section 9](#rules-church)).

![The five regions of the map and their seats](/rules/en/regions.webp)

*Regional borders layer, which draws the limits of the regions and names each one at the edge of the map. The name of a seat is written in color: Montpierre (`MPI`), Mont-Rouge (`MRB`), Bléfort (`BFL`), Prégrand (`PGR`) and Montperdu (`MPD`). The region of Montpierre has three villages, Châteaubois (`CBO`), Sylveverte (`SVT`) and its seat Montpierre, as well as the castle of Préchamp (`PCH`).*

<a id="rules-infrastructures"></a>

### Infrastructure

A territory carries at most one infrastructure:

| Icon | Infrastructure |
|---|---|
| <img src="/rules/icons/castle.webp" width="44" alt=""> | **Castle**: it defends (+{{castle_defense_bonus}}) and acts as a supply point. The castle of a fief's capital becomes a **city**. |
| <img src="/rules/icons/castle-capital.webp" width="44" alt=""> | **Capital**: a player's starting castle, topped with a crown. |
| <img src="/rules/icons/castle-ruin.webp" width="44" alt=""> | **Ruined castle**: it no longer defends and can no longer be pillaged. |
| <img src="/rules/icons/village.webp" width="44" alt=""> <img src="/rules/icons/village-3.webp" width="44" alt=""> | **Village**: level 1 to {{village_max_level}} (the number), it produces {{village_production}} R per level. |
| <img src="/rules/icons/village-ruin.webp" width="44" alt=""> | **Ruined village** (level 0): it produces nothing. |
| <img src="/rules/icons/village-fortified.webp" width="44" alt=""> | **Fortified village**: it defends like a castle. |
| <img src="/rules/icons/mill.webp" width="44" alt=""> <img src="/rules/icons/mill-3.webp" width="44" alt=""> | **Mill**: level 1 to 3 (the number), it produces `N` R per action season. |
| <img src="/rules/icons/depot.webp" width="44" alt=""> | **Supply depot**: a supply point that extends the grid. |

A castle, a fortified village and a supply depot only work while **active**:
members of a fief, a player's capital, or held by an army. Otherwise they are
**inert**. A **ruin** produces nothing. Infrastructure is built in winter
([section 5](#rules-winter)) and pillaged ([section 4](#rules-pillage)).

<a id="rules-houses"></a>

### Players and houses

Each player leads a **house**, recognizable by its color and its crest, and
bearing a family name (section 13).

**Setup.** Each house starts with:

- a **capital**: a castle on a non-mountain territory, with
  {{starting_resources}} R in stock and an army of {{starting_troops}}
  troops;
- {{starting_nobles}} free nobles;
- {{starting_outposts}} one-troop outposts on neighboring territories.

![Fiefs and occupations of four houses, with the player colors layer](/rules/en/houses.webp)

*Player colors layer. A solid fill marks a controlled territory: the fiefs of Préchamp (purple: `PCH`, `PRA`, `CBO`) and Moulinpré (green: `MOU`, `MAR`, `RVN`), and the capitals of Bléclair (red) and Étangrond (blue). Stripes mark occupation by an army: Terrelongue and Vergers by the reds, Joncvaux and Saulaie by the blues, and Châteaubois, which belongs to the purple fief, by a blue army (blue stripes on a purple ground).*

A house has **nobles**, who give the orders ([section 2](#rules-orders)), and
**armies** ([section 3](#rules-combat)), whose number of troops is
[capped](#rules-troop-cap). It holds fiefs
([section 7](#rules-fiefs)), keeps cards in hand
([section 10](#rules-bonus-cards)) and accumulates an **influence score**
([section 11](#rules-victory)). It is **eliminated** when it has no fief, no
capital and no army left.

| Icon | Meaning |
|---|---|
| <img src="/rules/icons/shield.webp" width="44" alt=""> | **Crest** of the house: the territory is controlled. |
| <img src="/rules/icons/shield-fief.webp" width="44" alt=""> | **Crowned crest**: capital of a fief, with its trigram. |
| <img src="/rules/icons/shield-grey.webp" width="44" alt=""> | **Greyed crest**: the territory is occupied by another player's army. |
| <img src="/rules/icons/noble.webp" width="44" alt=""> | Free **noble**, in the colors of the house. |
| <img src="/rules/icons/noble-fief.webp" width="44" alt=""> | **Fief holder**: crown and a surcoat in the house's arms. |
| <img src="/rules/icons/bishop.webp" width="44" alt=""> <img src="/rules/icons/cardinal.webp" width="44" alt=""> <img src="/rules/icons/pope.webp" width="44" alt=""> | **Bishop** (mitre and crosier), **cardinal** (scarlet hat and mozzetta) and **pope** (tiara). |
| <img src="/rules/icons/army.webp" width="44" alt=""> | **Army**: a banner shows its number of troops. |

<a id="rules-hand"></a>

### Cards

Each house keeps **cards in hand**, {{special_orders.hand_limit}} at most, all
decks combined. They come from two decks shared by all players:

- the **noble deck**: nobles to recruit and dignity cards
  ([section 6](#rules-noble-deck));
- the **event deck**: bonus cards you play for your own benefit or against a
  rival, and calamities that strike a region
  ([section 10](#rules-bonus-cards)).

**Drawing.** At the end of each action turn the hand refills by itself: you
draw up to {{special_orders.draw_orders_limit}} cards, as long as there is room. These cards come from the
event deck; a noble card is only drawn with the `T N` order
([section 6](#rules-noble-deck)), which then counts as one of the turn's
{{special_orders.draw_orders_limit}} cards. Calamities are mixed in with the bonus cards, so the more you draw
from the event deck, the more likely you are to meet one
([section 10](#rules-calamities)).

**Giving a card.** A house can give a card from its hand to another with the
special order `G CARD Pn` (`Pn` is the house identifier, shown next to its name). Each
gift costs an **embassy token**: every house starts with
{{special_orders.embassy_tokens_per_year}}, gains {{special_orders.embassy_tokens_per_year}}
each winter and never holds more than {{special_orders.embassy_token_cap}}; every house's token
count is public. A house gives and receives at most one card per turn. The gift is settled after
the draw, and the card can only be played the following turn. The receiver has nothing to accept;
only the two houses involved know.

**Above the limit.** A gift can take a hand beyond {{special_orders.hand_limit}}
cards. Before the draw, the excess cards — after discards and cards played — are discarded at
random: play or discard the excess yourself to choose what you keep.

![A house's hand in the order sheet](/rules/en/hand.webp)

*A house's hand (2 cards out of {{special_orders.hand_limit}}), under the box of upcoming calamities.
Noble, claim and bastard cards stand apart from bonus cards. The "?" on each
card opens the associated rule; you play them by typing them with the special orders.*

> **Note.** The counters under the hand (**Nobles**, **Events**) give the size
> of the decks. Click one to unroll every card it holds, with its number of
> copies: this content is public, only the order of the draw is random.
>
> ![The content of the noble deck and of the event deck](/rules/en/decks.webp)

### Calamities

A **calamity** is a card of the event deck that strikes a whole **region** for
one season: **plague**, **bad weather** or **bad harvest** (effects in
[section 10](#rules-calamities)). They are announced before they strike: the
list is in the "Upcoming calamities" box of the hand, and you can use your
cards to divert or cancel them.

The calamities layer shows them on the map: the calamity's icons hover over the
region it strikes.

![A bad harvest on the Bléfort region, with the regions and calamities layers](/rules/en/calamity.webp)

*Regions and calamities layers. The spring bad harvest (`BH`) strikes the
Bléfort region: cattle skulls cover its territories and a `BH` badge marks
its chief town.*

<a id="rules-seasons"></a>

### A year in four seasons

The number of years in a game is set when it is created. Each year has four
turns: **spring, summer, autumn** (the action seasons) and **winter**.

> **Note.** When an election is open in winter, a turn is inserted before
> winter to carry the candidate nobles (section 9).

**An action season** goes like this:

1. you give your orders through your nobles, play your cards, then **seal**
   your orders ([appendix C](#rules-sealing));
2. maneuvers and combats are resolved for everyone at the same time, dirty
   tricks included;
3. territory control is updated;
4. income and army supply are computed on these final positions;
5. you find your turn report at the start of the next season.

**Winter** is a management season: no moves, no combat. You invest, make
various purchases, draw cards, marry your nobles, and this is where elections
(bishops, pope, king) take place. See [section 5](#rules-winter).

<a id="rules-visibility"></a>**What is public, what is secret.** The map, armies, stocks, infrastructure
and noble positions are visible to everyone. Your **intentions** stay
secret: others see only the outcome. But some games of power — hostages,
spies… — can hand others what you thought only you knew. This secrecy holds
until the game ends: the chronicle of the realm, which sums the game up at
the end, then reveals every combat and every order of every turn to everyone
(who fought whom, with what forces, which noble led which army). During the
game, the chronicle only holds what is public and the combats you took part
in.

> [Appendix D](#rules-worked-example) walks through a full turn on an example.

---

<a id="rules-orders"></a>

## 2. Commanding: nobles and chains

<a id="rules-chain"></a>

### The order chain

Each action season (spring, summer, autumn), each free or hostage noble can
send orders to **one army** of their player, even a distant one. These orders
form a **chain**, or order sheet, written in advance: one line per order, in
the form `POSITION SYMBOL [targets]` (where the army is, what it does, toward
where).

![Two chains being written, an attack and a maneuver, and their marks on the map](/rules/en/chain.webp)

*Two chains being written: an attack (a line of swords towards the attacked army) and a maneuver (a trail of footprints), drawn on the map.*

The army applies **one line per season**, in order. Each line starts from the
position the army must be in at that moment. As soon as a line becomes invalid
(the army is not at the expected position), the chain is dropped and the army
stays put, with "No Orders".

> **Example.** An army in ROS receives this chain:
>
> ```orders
> ROS A BOI   # ROS attacks BOI
> BOI A ATL   # then BOI attacks ATL
> P ATL       # then pillages ATL
> ```
>
> | Season | Successful run | Interrupted run |
> |---|---|---|
> | Spring | `ROS A BOI`: the army attacks BOI, an empty territory, and settles there. | `ROS A BOI`: <span style="color:#b3261e">the attack fails</span> (defender too strong, tie), or the army is dislodged. It is not in BOI. |
> | Summer | `BOI A ATL`: it attacks ATL and enters it. | <span style="color:#b3261e">`BOI A ATL`: invalid, the army is not in BOI. The chain is dropped.</span> |
> | Autumn | `P ATL`: it pillages ATL. | *No order: the army stays put.* |

<a id="rules-chain-replace"></a>**Replacing a chain.** A new chain received by an army replaces the previous
one at once. Each noble issues only one chain per season. If two chains target
the same army in the same season, both are refused and the army keeps its old
chain.

<a id="rules-loops"></a>**Loops.** A line in parentheses, `(…)`, is retried every season instead of
breaking the chain, until the loop ends; the chain then moves on to the next
order. How it ends depends on the order (last column of the table below).

```orders
(ROS A BOI)   # retries BOI every season until it succeeds
BOI A ATL     # then attacks ATL
```

If the attack fails in spring and again in summer, it is retried; it succeeds
in autumn, and `BOI A ATL` is played the following spring.

<a id="rules-orders-table"></a>

### The orders

| Order | Effect | Loop `(…)` ends |
|---|---|---|
| `XXX A YYY`<br>`XXX A YYY n` | **Attack.** Enters `YYY`, across a [plain border](#rules-borders), fighting if needed. An army that attacks receives no defensive support, even if its attack fails. With a free noble leading the army, `n` troops can be [sacrificed](#rules-sacrifice) to strengthen the attack. | At the first success. |
| <a id="rules-support"></a>`XXX S YYY` | **Defensive support.** Strengthens the army that stays on `YYY`, provided it does not attack, whoever owns it. <a id="rules-support-cut"></a>Cancelled if `XXX` is attacked by another player (even if the attack fails, unless from `YYY`), dislodged or starving. | When the supported army leaves `YYY` (moved or dislodged). A cancelled support does not end the loop: it is retried the next season. |
| `XXX S YYY - ZZZ` | **Offensive support.** Strengthens the attack from `YYY` to `ZZZ`, whoever owns it. `XXX` must be adjacent to `ZZZ`. Cancelled if `XXX` is attacked by another player (unless from `ZZZ`), dislodged or starving. | When the supported attack succeeds, or there is no longer an army on `YYY`. A cancelled support is retried the next season. |
| `XXX M DEST1 DEST2 …` | **Maneuver.** Moves the army peacefully, splits it among destinations (`TER/N`: N troops, `TER+`: all remaining troops, `TER`: one troop) or keeps it in place, without fighting, across a plain border, a marsh or a lake. Groups leave at the end of the turn; the chain follows the group of the last destination ([details in appendix C](#rules-maneuver)). | When all its groups are delivered. |
| `P XXX` | **Pillage.** Degrades the territory's infrastructure and yields {{pillage_bonus}} R. With no infrastructure to pillage, the order is invalid. | When the territory has no infrastructure left to pillage. |
| `XXX T YYY N` | **Transfer.** Sends `N` R taken from the stock of the army's territory to an active castle or village, a supply depot, or an army of another owner, within {{supply_range}} territories of the sender's [supply grid](#rules-supply-network). Runs after combats and maneuvers; the army does nothing else that turn ([details in appendix C](#rules-edge-cases)). | When the stock is no longer enough (it then sends what is left). |

The details (maneuvers, nobles, transfer caps, edge cases) are in
[appendix C](#rules-edge-cases).

---

<a id="rules-combat"></a>

## 3. Combat

### What triggers a combat

A territory never holds more than one army. An army that **attacks** a
neighboring territory (across a plain border, see "Borders") held by another army triggers a combat; toward an empty
territory, it simply advances.

The armies on territories neighboring the attacked one can **support** either
side: the attacker (offensive support) or the defender (defensive support).
Their strength adds to that of the army they support.

![An attack with support against a defense with support, drawn on the map by three houses](/rules/en/combat.webp)

> **Example.** Red orders `GFO A TPR`: the 2-troop army of Grangefort attacks
> Terrepierre, held by 2 blue troops. Red supports it with the 2-troop army of
> Bléfort (`BFL S GFO - TPR`); green, another player, supports the blue defense
> with the 2-troop army of Préal (`PRA S TPR`). A noble accompanies each of the
> armies of Grangefort, Bléfort and Préal; Terrepierre has none. Each support is
> worth the size of its army, `+2`: the noble of a supporting army adds nothing.

<a id="rules-borders"></a>

### Borders

Each border between two territories has a type, visible on the map, that decides
what crosses it:

| Border | Attack | Support | Maneuver |
|---|---|---|---|
| Plain | yes | yes | yes |
| Marsh | no | yes | yes |
| Lake | no | no | yes |
| Mountains | no | no | no |

- **An attack** (`A`) only crosses a plain border.
- **Support** also crosses a marsh: it is the default adjacency, which also
  applies to retreats, supply, troop recruitment, plague protection, mills and
  fiefs (a fief does not extend across a lake or across mountains).
- **The maneuver** (`M`) is the only order that crosses a lake.
- Two territories that touch only at a point are linked by a lake (only the
  maneuver crosses it: they are neighbors for it, a shortcut) or by mountains
  (nothing crosses). A lone icon marks that point.

Below, "neighbor" means a territory reached by support (a plain border or a
marsh); the attack and the maneuver state their own neighborhood.

<a id="rules-army-strength"></a>

### Who wins

The **strength** of an army, attacking or defending, is the sum of:

- its size in troops;
- **+{{noble_command_bonus}}** if one of your free nobles accompanies it;
- the size of each army supporting it (without its noble bonus: the noble of a supporting army adds nothing);
- in attack only, the troops [sacrificed](#rules-sacrifice);
- in defense only, **+{{castle_defense_bonus}}** with an active castle or
  fortified village, **+{{city_defense_bonus}}** with a city (the castle of a
  fief capital).

<a id="rules-stalemate"></a>The strongest wins if it is alone at the top. In a tie, **the defense has the
edge**: the attacking army stays where it is. The beaten army is
**dislodged**: it retreats (see below) and the attacker enters its territory.

> **Example (the attack wins).** At Grangefort, the attack weighs 2 troops,
> plus 1 for the noble, plus 2 of support: **5**. At Terrepierre, the defense
> weighs 2 troops, plus 2 of support: **4**. The attack wins: the army of
> Terrepierre is dislodged and the army of Grangefort enters.

> **Example (tie).** If the noble of Grangefort is absent, the attack
> only weighs 4, like the defense: the defense has the
> edge and the army of Grangefort stays where it is.

![Two tied attacks on Terrepierre, drawn on the map](/rules/en/combat-tie.webp)

> **Example (two tied attacks).** Terrepierre is empty. Red orders `GFO A TPR` (1 troop from
> Grangefort) with the support `BFL S GFO - TPR` (1 troop from Bléfort): the
> attack weighs 1 + 1 = **2**. Blue orders `VLP A TPR` (2 troops from
> Vergerlong): **2** as well. No noble is present. A tie: nobody enters
> Terrepierre, the armies stay where they are.

- Several attacks tied on the same territory: none of them gets in.
- <a id="rules-head-on"></a>Two armies attacking each other: the stronger dislodges the other.
- Attacks in a circle (A→B, B→C, C→A) all succeed if nothing stands in the
  way.
- Attacking your own army is a combat like any other. Two of your armies
  attacking each other both fail.
- An army that enters a territory **occupies** it: see [Control and
  occupation](#rules-control).

<a id="rules-sacrifice"></a>

### Sacrificing troops

An army led by a free noble can **wager** `n` more troops on its attack
(`GFO A TPR 2`), at most the size of the army.

- The stake adds to the attack's strength, but not to its supports'.
- If the attack fails (a tie included), the `n` troops are lost.
- If it wins, only the troops needed to win are lost, at most `n`: none if the
  attack would have won without the stake.
- An army reduced to zero troops disappears. Its noble is captured by the
  attacked army if it holds its territory and has a noble; otherwise they die.

> **Example.** Without the support of Bléfort, the attack from Grangefort only
> weighs 2 troops + 1 for the noble = 3, against 4. With `GFO A TPR 1`, it
> weighs 4, tied with the defense: it fails and the sacrificed troop is lost.
> With `GFO A TPR 2`, it weighs 5 and wins, but it loses the 2 sacrificed
> troops, since it needed them: the army disappears.

<a id="rules-retreat"></a>

### Retreating

An army that is **dislodged**, driven off its territory by a winning attack,
falls back whole to a neighboring territory. An attack that fails does not
move. The retreat territory is chosen as follows:

1. an empty territory controlled by the player (a member of one of their
   fiefs, or their capital), even if it is attacked this turn;
2. another empty territory, with no active castle, not attacked this turn;
3. a neighboring army of the same player, which absorbs the dislodged army.
   Non-famished armies are chosen first, then the smallest. The absorbing army
   gains `N − 1` troops (1 if the dislodged army has only one): one troop is
   lost in the merge.

With nowhere to go, the army is **destroyed**. Tie-breaks are in
[appendix C](#rules-retreats).

> **Note.** All the combats of a turn are resolved at the same time, retreats
> included. Two dislodged armies whose only way out is the same empty territory
> are therefore both destroyed if they belong to different players.

### Nobles and armies

A noble always accompanies an army, which acts as their escort and which they
follow in all its moves. A free noble gives the army that accompanies them:

- **+{{noble_command_bonus}}** strength;
- the ability to [sacrifice troops](#rules-sacrifice) when attacking;
- the ability to conquer the capital of a fief (see
  ["Fiefs"](#rules-fiefs)).

These advantages do not stack: several nobles on the same army give them only
once. Some nobles offer others through their dignities (see
["Dignities"](#rules-dignities)). Nobles count neither in losses nor in supply.

When an army is **destroyed**, its nobles are captured and become hostages of
the army of another player holding the territory; otherwise, they die.

A noble can send orders to any army of their player (section 2), but only the
one who accompanies it gives the bonus.

---

## 4. Feeding your armies

<a id="rules-army-cost"></a>

### The cost of an army

Supply is computed **at the end of every action season**, never in winter.
A single troop needs one ration, and every extra troop doubles the need:

| Size | 1 | 2 | 3 | 4 | 5 |
|---|---:|---:|---:|---:|---:|
| Rations | {{army_cost.1}} | {{army_cost.2}} | {{army_cost.3}} | {{army_cost.4}} | {{army_cost.5}} |

### Where the food comes from

<a id="rules-supply-network"></a>

1. **The territory's terrain** feeds the army standing on it: plain
   {{ration_terrain.plain}}, forest {{ration_terrain.forest}}, hill
   {{ration_terrain.hill}}, mountain {{ration_terrain.mountain}}, swamp
   {{ration_terrain.swamp}}.
2. **The rest comes from the supply grid.** It links the supply points of a
   player (active castles and villages, supply depots, the capital outside a
   fief) that are at most **{{supply_range}} territories** apart. An army within
   **{{supply_range}} territories** of one of them draws on **every stock of the
   grid**, nearest first. An enemy or neutral army cuts the link and stops the
   range; a point the enemy occupies leaves the grid, while a castle, village or
   depot that an army occupies in enemy land joins its occupier's. An army first
   eats the stock of the territory it occupies.

![A fief whose grid is cut by an enemy army: one army is supplied, the other starves](/rules/en/territory.webp)

*"Grid" and "Supply lines" layers. The red fief (BLA, FGR, SVT) has 12 R in stock
at Sylveverte, enough to feed the army of Vergers. But a blue army at Fougères
cuts the grid (link interrupted, with a bar at each end): those stocks are out of
reach. The castle of Bléclair alone feeds the army of Terrelongue (filled dots,
`2/2`), but not the one of Vergers (hollow dots, red pastille with a crossed-out
loaf: 6 rations out of 14).*

A thick line in a house's colour links two points of its grid. The treasury
summary shows the projected famine risk. It is an estimate: it replays the
end-of-turn supply with the orders as currently drafted, taking into account
the announced calamity and the bonus cards already written, but not cards yet
to come nor a last-minute transfer or maneuver. It is never shown in winter.

<a id="rules-income"></a>

### Income and production

- **Seigneurial rent** (fief territories):
  - Each action season, a fief territory yields {{seigneurial_rent}} R, +1 R
    with a village, +1 R for the fief's capital.
  - It is paid directly onto the fief's capital: it cannot be intercepted.
  - A territory occupied by the enemy pays nothing; if the fief's capital is
    occupied, the whole fief's rent is lost.
  - The [seigneurial tax](#rules-bonus-cards) doubles it for a fief.
  - An [Abundant harvest](#rules-bonus-cards) card doubles the income of the
    fief's territories in the region concerned.
  - The [Bad harvest](#rules-calamities) calamity removes the income of the
    fief's territories in the region concerned.
- **Occupation income** (occupied territories):
  - A territory occupied by an army yields {{seigneurial_rent}} R (+1 R with a
    village) to its occupier's capital, if a noble of theirs is present on it.
  - It also applies to an enemy fief's territory or an enemy capital, but does
    not add to the rent of a fief of the same player.
  - A capital outside a fief pays without a noble as long as no enemy army
    occupies it.
  - It is doubled by an [Abundant harvest](#rules-bonus-cards) and removed by
    the [Bad harvest](#rules-calamities) calamity, but not doubled by the tax.
- **Production** (villages and mills):
  - Each produces every action season into its own stock, without reaching any
    capital. Production is doubled by [Fair weather](#rules-bonus-cards) and
    removed by the [Bad weather](#rules-calamities) calamity.
  - Stocks only move to feed an army: through a transfer (`T`) or in winter.
  - An army that occupies a territory can consume or ship the stock there,
    whoever owns it; the owner cannot reach it.
  - **Village**: level from 0 (ruin) to {{village_max_level}}, it produces
    {{village_production}} R per level.
  - **Mill** of level `N`: it produces `N` R, poured into the nearest village
    or castle (a village at equal distance; ruins excluded, within
    {{supply_range}} territories, of the same allegiance: the same player, or
    neutral for a neutral mill), otherwise kept in place. The tithe diverts it.

<a id="rules-famine"></a>

### Famine

An army short of rations is **famished** until the next supply. Its
**supplied value** `s` is the largest size it could have fed. A famished
army:

- defends at strength `s − 1`, without noble bonus;
- **cannot attack, support or transfer** (it can receive a transfer);
- can be targeted by a Revolt card (section 10).

If it is still hungry at the next supply, it first pillages the
infrastructure on its territory. If that is not enough, it **loses troops**
until it is back down to `s`. At `s = 0`, it disappears and its nobles die
with it.

> **Good to know.** You always have one full season to react: move the army
> closer to a source, split it, or send it food. The groups a
> maneuver creates stay famished until the next supply, but each one, being smaller,
> is easier to feed.

<a id="rules-pillage"></a>

### Infrastructure and pillage

A territory carries a single infrastructure, active or inert (see
[Infrastructure](#rules-infrastructures)).

| Infrastructure | Role | If pillaged |
|---|---|---|
| Castle | Defense +{{castle_defense_bonus}}, source, receives its fief's rent if it is its capital | Falls into ruin |
| Village | Produces {{village_production}} R per level into its stock, +1 R to its territory's rent | Loses 1 level (0 = ruin) |
| Fortified village | Like a village, plus a castle's defense | Its wall falls |
| Mill | `N` R per season | Loses 1 level, disappears at level 1 |
| Supply depot | Grid territory, pays winter investments, repatriates its surplus to the capital and receives a resource in the winter handout | Disappears |

A ruin cannot be pillaged and produces nothing. The stock of a pillaged
infrastructure is added to the pillager's loot.

---

<a id="rules-winter"></a>

## 5. Winter: build and invest

<a id="rules-winter-sheet"></a>

### Winter orders

In winter, you fill in a sheet of direct orders, without chains. The interface
offers helpers for most orders, but you can also write them by hand. The main
investments (the full list is in [appendix B](#rules-winter-orders)):

| Order | Description | Cost |
|---|---|---|
| `R T XXX` | **Recruit a troop.** | {{costs.troop}} R |
| `D T XXX` | **Dismiss a troop.** | free |
| `C M XXX` | **Mill.** Builds or upgrades a mill. | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} R |
| `C C XXX` | **Castle.** Builds a castle, or fortifies a village. | {{costs.castle}} R |
| `C D XXX` | **Supply depot.** | {{costs.supply_depot}} R |
| `T F NNN XXX YYY ZZZ…` | **Found a fief**, or **split** it on territories of one of your fiefs. | {{costs.fief_per_territory}} R per territory (split: {{costs.split_per_territory}} R per detached territory) |
| `T X NNN XXX YYY` | **Annex** a territory to a fief. | {{costs.annex_per_territory}} R |
| `T R NNN XXX` | **Raise a fief by one rank.** | {{costs.rank_per_territory}} R per territory |
| `T C HHH` | **Renounce** a claim. | free |
| `T D NNN XXX` | **Renounce** an exiled or usurped title. | free |
| `E C XXX` | **Designate your capital.** | free |
| `G XXX YYY N` | **Give** R to another player. | free |

- **Payment** is taken from the stock of the target territory, then from the
  stocks of the supply grid that reaches the target (castles, villages and
  supply depots), nearest first; the last resource of a village, castle or
  depot is taken only as a last resort. If the total
  falls short, or the target is outside all of your grids, the order is refused
  and nothing is taken.
- **You only build at home**: the territory must be controlled by you and not
  occupied by the enemy.
- **Gifts go first.** The R given only arrive once every gift has been paid: they
  fund their recipient's spending, but cannot be given again on the same winter.

![Four winter orders and their spending on the map](/rules/en/winter.webp)

*Winter orders layer: two recruitments (`R T BLA`, `R T TLP`), a mill
(`C M VER`) and a supply depot (`C D TLP`). The `-X (Y)` tags on the stock of
Bléclair show what line `Y` takes from it (`X` R). The sheet totals the spending,
8 R out of 40, and what will be left in stock. With several supply grids, the
available total is given per grid: a grid only pays for the lines that concern
it.*

<a id="rules-troop-cap"></a>

### Troop cap and demobilization

The number of troops a house can keep is capped. The cap is the sum of:

- {{troop_cap.per_noble}} troops per noble of the house (hostages count for
  their own house, nobles in a dungeon for nobody);
- {{troop_cap.per_territory}} troops per territory of its fiefs or capital,
  occupied or not;
- a bonus per fief by rank: {{troop_cap.fief_rank.barony}} for a barony,
  {{troop_cap.fief_rank.county}} for a county,
  {{troop_cap.fief_rank.marquisate}} for a marquisate,
  {{troop_cap.fief_rank.duchy}} for a duchy;
- the guard of the king ({{troop_cap.king_guard}}), of the queen
  ({{troop_cap.queen_guard}}) and of the pope ({{troop_cap.papal_guard}}), when the
  house owns them and they are out of the dungeon (a regent cumulates the queen's
  and the king's guard).

A troop beyond the cap cannot be recruited. Troops exceeding it when winter opens
vanish at its end, unless the house raises the cap or dismisses troops itself
(`D T XXX`). Under the counter of the winter sheet, a foldable block details how
the cap is computed and lists the armies that would vanish, in order.

![The winter sheet and the map facing an exceeded troop cap](/rules/en/troop-cap.webp)

*The winter sheet shows `troops/cap`: here 15/10, with a dismissal already
written (`D T VER`, "−1" badge on Vergers), so 5 troops would still vanish at
the end of winter. An army's "−n" badge ("−4" at Vergers, "−1" at Terrelongue)
shows what would be demobilized: armies without a noble first, the farthest from
the supply grid first. An army led by a noble always keeps one troop.*

### Elections

Winter is also when votes are cast in elections, when candidates have declared
themselves: see [section 9](#rules-church).

<a id="rules-winter-resolution"></a>

### Resolving the winter

Winter orders resolve in steps, in a fixed order: the pope's sanctions,
royal orders, management, inquiries and filed trials, dissolutions,
marriages, elections, investiture, end of winter, then judgments and
assassinations. The details are in [appendix B](#rules-winter-orders).

<a id="rules-winter-stocks"></a>

### Keeping the stocks

The end of winter reduces the stocks in three steps:

1. **Repatriation.** Each village, each castle other than the capital and each
   depot keeps 1 R; the rest joins its fief's capital (or the house's capital outside a
   fief) if the grid links it. A point the grid does not link to its capital, and
   a ruined village, keep their stock.
2. **Handout.** The capital's stock is handed out, 1 R at a time, to the empty
   castles, villages and depots of the grid, nearest first, until each keeps a
   resource or the capital has only 1 R left.
3. **Keeping.** Each castle, village, mill and depot keeps only its stock
   divided by {{winter_stock_divisor}}, rounded up (5 R becomes 3 R). What is
   lost feeds [prosperity](#rules-prosperity).

A territory occupied by the enemy neither receives nor sends anything back, and
neither does a supply point outside the capital's grid.

<a id="rules-prosperity"></a>

### Prosperity

Every {{prosperity_loss_threshold}} R lost over the winter, across the whole map,
founds or grows a village near where the stock was lost.

---

## 6. Nobles, marriages and dignities

<a id="rules-noble-deck"></a>

### The noble deck

Nobles are drawn from a **deck shared** by all players, which mixes noble
cards (a first name, a sex) and dignity cards (see
[Cards](#rules-hand)).

| Order | Description | Cost |
|---|---|---|
| `T N` | **Draw** a noble card, once per turn, as long as the hand is not full. | free |
| `R N CCC XXX` | **Recruit** the noble of card `CCC` onto `XXX`, a castle or village of yours where one of your armies stands. The noble can give orders from the next season on. He arrives with the army: if it is ordered to move (a maneuver included) the same season, he follows it, according to his noble markers if he has any, otherwise to the last territory of the maneuver. | free |
| `R N CCC XXX EON` | **Recruit a lady under a male identity**, playing the D'Éon card at the same time: `CCC` must be a lady (see [Dignities](#rules-dignities)). | free |
| `D C CCC` | **Discard** a card from the hand. | free |

You own at most {{noble_limit}} living nobles; each bastard raises this cap by
1, up to {{noble_limit_max}}.

Noble cards (`R N`), claim cards (`C N`) and dignity cards (`D N`) can be
played in any season: in spring, summer and autumn you write them in the
special orders box; in winter, on the winter sheet. They take effect at the
start of the turn, before any movement.

<a id="rules-hostages"></a>

### Hostages and prisoners

A captured noble is held by the player whose army took them, either as a
**hostage** or in the **dungeon**. The captor chooses, and can change their
mind each winter.

- A **hostage** can still issue a chain for their player, but their captor
  reads it.
- In the **dungeon**, nothing is commanded: the prisoner's dignities and religious
  titles are suspended.

A captured noble becomes a hostage by default; only a **bastard** goes straight
to the dungeon.

These winter orders manage prisoners, and a free noble can also be entrusted to
another player:

| Order | Description | Cost |
|---|---|---|
| `O N NNN` | **Hostage**: puts the prisoner `NNN` in hostage status. | free |
| `P N NNN` | **Dungeon**: puts the prisoner `NNN` in the dungeon. | free |
| `H N NNN XXX [O\|P]` | **Hand over** the noble `NNN` to another player's army standing on `XXX`, who need not accept. A prisoner keeps their status, and is freed if the army is their owner's: that is how you return one. One of your own free nobles becomes that other player's hostage, a pledge useful in negotiations, a marriage for instance. The `O` or `P` option forces hostage or dungeon status; without it, the status is kept. | free |

<a id="rules-marriages"></a>

### Marriages and alliances

Two free, unmarried nobles of different sexes and of two different players
marry in winter if **each player** writes the matching order. Without it, the
marriage is refused.

| Order | Description | Cost |
|---|---|---|
| `M N NNN MMM` | **Marry** your noble `NNN` to the noble `MMM` of another player. The other player must write `M N MMM NNN` the same winter. | free |

A bishop, a cardinal or the pope cannot marry while holding the title.
Marriages are concluded before elections: a man who is both betrothed
(matching orders) and a candidate is married first, his candidacy is withdrawn
and the votes backing him are lost.

Each marriage has a **weight**: that of the weaker spouse, plus
{{alliance.density_bonus}} for each other marriage between the same two
houses. A noble's weight adds up:

- their **succession rank** in their house: {{alliance.succession_rank.first}}
  for the first, {{alliance.succession_rank.second}} for the second,
  {{alliance.succession_rank.other}} for the following ones;
- the rank of their **highest title**: baron {{alliance.title_rank.barony}},
  count {{alliance.title_rank.county}}, marquis {{alliance.title_rank.marquisate}},
  duke {{alliance.title_rank.duchy}}, king {{alliance.crown_rank}}.

Marriages are ranked by weight, the oldest first when tied:

- **The head marriage** is the best ranked for both of its houses. It serves to
  **win together**: it forms a **full alliance**, whose two scores add up
  toward a **shared victory**. Neither house can win alone.
- **The other marriages** are **influence marriages**. Between allies, they
  **strengthen the alliance**: each extra marriage between the same two houses
  adds {{alliance.density_bonus}} to the weight, so a marriage with another
  family is less likely to take the head marriage's place. With another house,
  they **earn points**: each house gains as many points as the titles held by
  the other house's spouse (1 per fief they hold, plus 1 if they are king).
- A bastard's marriage earns points like any influence marriage, but never becomes a head marriage.

> **Example.** The blue house and the red house are joined by two marriages:
> Comte Baudouin (3rd of his house) with Comtesse Alix (5th), and Baron
> Bertrand (4th) with Baronne Aliénor (6th).
>
> - Baudouin and Alix each weigh {{alliance.succession_rank.other}} +
>   {{alliance.title_rank.county}} (succession rank + county) =
>   {{alliance.weight_county}}. The couple weighs {{alliance.weight_county}} +
>   {{alliance.density_bonus}} (the other marriage) = **{{alliance.weight_head}}**.
> - Bertrand and Aliénor each weigh {{alliance.succession_rank.other}} +
>   {{alliance.title_rank.barony}} (succession rank + barony) =
>   {{alliance.weight_barony}}. The couple weighs {{alliance.weight_barony}} +
>   {{alliance.density_bonus}} = **{{alliance.weight_second}}**.
>
> The first marriage is the head marriage of both houses; the second is an
> influence marriage. The weaker spouse is what counts: with no title, Alix
> would weigh only {{alliance.succession_rank.other}}, the first marriage
> {{alliance.weight_untitled}} and the second would become the head marriage.
>
> ![Two marriages between the blue house and the red house, with simulated titles](/rules/en/marriages.webp)
>
> *Simulation in the "Lineage and alliances" view: the head marriage carries
> the golden ornament, the other a plain circle. The titles (counties and
> baronies) are founded as a hypothesis.*

The **Lineage and alliances** view shows the families, marriages and claims,
and offers a victory simulator.

<a id="rules-claims"></a>

### Claims

A noble recruited during a marriage between one of a player's nobles and
a fief-holding noble or king of another player can claim the latter's titles,
with a claim card (`CLM`). When the targeted noble dies, their fiefs pass to the
first living heir, from the oldest Claim to the most recent. A Claim is public.

- If, at that moment, the fief's capital carries an army with a free noble
  (the former owner's garrison included), that noble usurps the fief and the
  heir receives the **exiled** title; otherwise the heir becomes the holder.

| Order | Description | Cost |
|---|---|---|
| `C N HHH CCC` | **Claim** the titles of the noble `CCC` of another player for the heir `HHH`, with a `CLM` card. | free |
| `T C HHH` | **Renounce** the Claim of the heir `HHH`: the card returns to the discard pile. | free |

Details in [appendix C](#rules-claims-details).

<a id="rules-dignities"></a>

### Dignities

A dignity card is played on any noble, yours or someone else's; the D'Éon card
is the exception: it is played with the lady's noble card, at recruitment. A
dignity is worth no influence point: its value lies in its effects, of two
kinds:

- **permanent effects**: a bonus, a protection or a piece of information that
  holds as long as the dignity is carried (D'Arc, Castellan, Abbess,
  Herbalist, D'Éon, Correspondent, Spy, Poisoner);
- **special orders**: one ritual per noble and per winter (Astrologer, Witch,
  Enchantress).

| Order | Description | Cost |
|---|---|---|
| `D N NNN CCC` | **Confer** the dignity of card `CCC` on the noble `NNN` (`ABB` also names a region). | free |
| `R N CCC XXX EON` | **Recruit** the lady of card `CCC` under a male identity, with the D'Éon dignity (same order as recruitment, see [The noble deck](#rules-noble-deck)). | free |
| `D A NNN CAL` · `D S NNN CAL` · `D E NNN CAL` | **Ritual** of the Astrologer (strikes an announced calamity), the Witch (steers it to her region) or the Enchantress (turns it away from her region); `CAL` is the calamity type. One ritual per noble and per winter. | free |

- **The bastard** (`BAS`) is played on any noble. It raises your noble cap,
  closes the line of succession, cannot be king, and its marriage is not an
  alliance.
- **Ladies' dignities** are only played on a lady, who carries at most one
  visible and one hidden. A **blocked** dignity forbids marriage; a **free**
  dignity allows it.
- **Visible dignities** (known to everyone): D'Arc, Castellan, Abbess,
  Herbalist, Astrologer.
- **Hidden dignities** (known only to their player): D'Éon, Correspondent,
  Spy, Poisoner, Witch, Enchantress. A hidden dignity can only be played on a
  lady of your own house.

| Dignity | Code | Marriage | Effect |
|---|---|---|---|
| D'Arc | `ARC` | Blocked | +1 strength to the army she commands, attacking or defending (not supporting). |
| Castellan | `CTL` | Free | In a castle, after each resolution, reveals the current chain of every army on the fiefs of the castle's owner; the chain stays known and is refreshed each turn until it is obsolete; a chain that ends during the resolution is known for that turn. |
| Abbess | `ABB` | Blocked | Tied to a region (her bishopric), chosen when played: at the resolution of the turn, if she stands on a territory of that region, she learns every chain whose first army stands there, even if it carries on elsewhere. Outside her region she sees nothing. Her bishopric is shown in the "Realm" tab. |
| Herbalist | `HRB` | Blocked | Shields her territory and its neighbors from plague; her army eats 2 rations less. |
| Astrologer | `AST` | Free | Shows 4 upcoming calamities; `D A NNN CAL` strikes one off per winter. |
| D'Éon | `EON` | Free (with a woman) | Hidden: played with the lady's card (`R N CCC XXX EON`), she appears as a man; only you know her identity. In a castle or a village, after each resolution she reveals the current chain of every army in her region (same mechanism as the Castellan). |
| Correspondent | `COR` | Free | Hidden: as a player's hostage, reveals the orders they give this turn. |
| Spy | `ESP` | Free | Hidden: as a player's hostage, she shows you their whole hand in the turn report ("Hands seen by your spy" section). |
| Poisoner | `EMP` | Free | Hidden: enemy armies in her region eat 1 ration more. |
| Witch | `SOR` | Free | Hidden: `D S NNN CAL` steers a calamity toward her region. |
| Enchantress | `ENC` | Free | Hidden: `D E NNN CAL` keeps a calamity away from her region. |

Hidden dignities are known only to their player, until an inquiry, a capture
or a trial reveals them. When the D'Éon, the Witch or the Enchantress is
revealed she is excommunicated ex officio. The finer rules of each dignity are in appendix C.

---

## 7. Fiefs, control and occupation

<a id="rules-fiefs"></a>

### Fiefs

A **fief** is a group of a player's territories, held by a titled noble.

- Its title follows its size: **barony** (3 territories), **county** (4),
  **marquisate** (5), **duchy** (6 or more).
- The castle of its capital becomes a **city**.
- It is worth **1 influence point**, whatever its rank.

**Founding a fief** is done in winter with `T F`, in two ways:

- **on free territories**: at least 3 contiguous territories, controlled by the
  player but outside any fief, with no enemy army; the first, the **capital**,
  carries a castle that was not built or rebuilt the same winter;
- **by splitting a fief** the player owns: you detach from a single fief a group
  of at least 3 contiguous territories, never the original fief's capital,
  whose new capital carries a castle (built or rebuilt in an earlier winter).
  Conditions:
  - the new fief ranks strictly below the original one (a county yields a fief
    of 3 territories, a marquisate 3 or 4, a duchy 3 to 5);
  - the original fief keeps at least 3 territories in one piece;
  - its title does not change.

If its holder dies, the fief passes to the heir of a claim if there is one
([Claims](#rules-claims)). Without an heir, it becomes **vacant** and stays with
your player: it still produces and still counts. Name a new holder with `T A`,
otherwise the first noble of your line receives it at the end of winter.

![Simulation: Dame Alix's death passes her fief to Dame Mathilde](/rules/en/succession-death.webp)

*Simulation in the "Lineage and alliances" view ("hypothesis": nothing is
committed). Dames Zoé (no. 3), Astrid (no. 4) and Alix (no. 5) each found a
barony, in the order of the line of succession. Dame Alix dies: her barony
passes to Dame Mathilde, who had a claim on her titles (dotted line from the
couple to their heir). Without that claim, the barony would have become vacant.*

**Occupying, then conquering a fief.** An enemy army that occupies a fief's
capital only **occupies** it: its territories stay with its player
([Control and occupation](#rules-control)). The fief is **conquered** only if
that army carries a **free noble** (neither hostage nor prisoner): the whole
fief then passes to the conqueror, the noble becomes the **usurper** and the
previous holder the **exile**, whose title has no effect. A vacant fief that is
conquered passes to the conqueror with no usurper or exile, and stays vacant.
Retaking the capital with an army, with or without a noble, restores the exile.
Details in [appendix C](#rules-usurpation).

<a id="rules-succession-line"></a>**The line of succession** is the order in which you recruited your nobles,
bastards always last. A noble only receives a title if the nobles **of the
same sex** ahead of them already hold a title at least as high. Clergy block
no one.

![A house's nobles and their succession rank](/rules/en/succession.webp)

*The number in the badge is the succession rank. Here, Dame Alix (no. 5) can
only receive a title if Dame Zoé (no. 3) and Dame Astrid (no. 4), the ladies
ahead of her, already hold one at least as high; nobles no. 1 and no. 2 do not
count, since they are men. No. 1 is the pope and no. 2 a bishop: clergy block no
one, so these two nobles can receive a title without distinction.*

| Order | Description | Cost |
|---|---|---|
| `T F NNN XXX YYY ZZZ…` | **Found** a fief held by `NNN`, with capital `XXX` (a castle), on free territories of the player or, to **split** it, on territories of a single one of their fiefs. | {{costs.fief_per_territory}} R per territory (split: {{costs.split_per_territory}} R per detached territory) |
| `T X NNN XXX YYY` | **Annex** the neighboring territory `YYY` to the fief whose capital is `XXX`; the king's agreement is required if it lies in another fief. | {{costs.annex_per_territory}} R |
| `T R NNN XXX` | **Raise** the fief one rank, once per winter, no higher than duchy. | {{costs.rank_per_territory}} R per territory |
| `T A NNN XXX` | **Assign** a vacant fief to the noble `NNN`. | free |
| `T D NNN XXX` | **Renounce** the exiled or usurped title of `NNN` on the fief `XXX`. | free |

<a id="rules-control"></a>

### Control and occupation

The **control** of a territory belongs to the player who leads the fief it is
part of. **Occupation** is the presence of an army on the territory, whether it
is neutral or controlled.

- **Outside a fief**, a territory is yours as long as one of your armies
  stands on it; it turns neutral again as soon as it leaves.
- **A fief is solid.** Its members stay yours even when occupied by the
  enemy. Only conquering the **fief's capital** brings it down, and that
  takes an army accompanied by a free noble (see "Fiefs" above). Without a noble,
  the army occupies the capital without taking it.
- **A territory occupied by the enemy** cuts your supply grid and accepts no
  winter investment. Its stocks stay in place: you cannot reach them, and
  the occupier can consume them. In a fief, it pays no rent. An occupied
  castle, village or depot joins the occupier's grid
  ([supply](#rules-supply-network)).
- **A neutral revolt army** only occupies a territory: it never takes control
  of it.
- **Your capital** stays yours, even when empty.

---

## 8. Royalty

<a id="rules-crown"></a>

### <img src="/rules/icons/king.webp" width="28" alt=""> The crown

The **king** is a man, not a bastard, who cannot be pope. He reigns for life.
The crown is worth **1 influence point** to his house, on top of its fiefs. His
wife is the **queen**.

<a id="rules-royal-election"></a>

### The royal election

An election opens at the start of winter when the throne is vacant and:

- **at least 3 titled nobles** can vote (see "Votes");
- the clergy can give the **anointing**: there are at least **two bishops, or a
  cardinal or the pope**, holding the title and not in the dungeon.

It is reassessed every winter as long as these conditions hold. It follows the
[call to candidacies](#rules-candidacies).

- **Candidacy**: a man, free or hostage (not in the dungeon), not a bastard, not
  excommunicated, who holds at least one fief, and who is neither bishop,
  cardinal nor pope, nor elected bishop or pope this winter. His marital status
  is irrelevant. One candidacy per player. With no declared candidate, the
  election does not take place and the throne stays vacant.
- **Votes**: each titled noble gives **one vote** to their player, who casts it
  on a declared candidate. Titled nobles are the holders of a fief (a vacant
  fief excluded), a bishopric, the cardinalate or the papacy, ladies included
  for fiefs; a noble with several titles votes only once. A title won this
  winter does not vote, an excommunicated noble has lost their religious titles,
  a noble in the dungeon does not vote, and a hostage's vote goes back to their
  house.
- **Winner**: alone at the top, with **at least 3 votes**, including the
  **anointing**: two bishops' votes, or one vote from a cardinal or the pope.
  Without the anointing, nobody is elected (the runner-up does not take his
  place) and the throne stays vacant until the next winter. The winner is
  crowned at the investiture, at the end of winter: the crown gives no vote and
  no power before the next winter.

| Order | Description | Cost |
|---|---|---|
| `K R NNN` | **Candidacy** of the noble `NNN` for the throne, during the call to candidacies. | free |
| `V R NNN` | **Vote** for the declared candidate `NNN`, in winter. | free |

**When the king dies**, his first eligible Claim heir receives the crown, with no
election. Otherwise the queen rules as regent and the throne is vacant.

<a id="rules-royal-powers"></a>

### The king, the queen and the regent

The king keeps his powers as a hostage. If he is in the dungeon, the queen rules
as **regent** in his place, with his powers.

- **Royal rent**: 1 R per fief on the map (vacant ones included) each action
  season, paid to the capital of the king's house, even when he is captured. The
  queen receives half; with the throne vacant, the regent receives the king's
  rent on top of her own.
- **Guard**: on top of the [troop cap](#rules-troop-cap), the house keeps
  {{troop_cap.king_guard}} troops for the king and {{troop_cap.queen_guard}} for
  the queen, as long as they are not in the dungeon (a regent gets both).
- **Royal tax**: the Tax card played by the king on a fief that is not his
  ([section 10](#rules-bonus-cards)).
- **Royal orders**: the king or regent issues at most
  {{royal.orders_per_winter}} of each type per winter, free, resolved before the
  management orders. `KKK` is the noble of the king or regent. An order whose
  authorized order is absent this winter is consumed with no effect.

| Order | Description | Cost |
|---|---|---|
| `W X KKK XXX YYY` | **Authorize the annexation**: the fief with capital `XXX` may annex the territory `YYY` of another fief. Goes with its owner's `T X`, the same winter. | free |
| `W R KKK XXX` | **Make free** the rank raise (`T R`) of the fief with capital `XXX`, requested the same winter by its holder. | free |
| `W F KKK XXX` | **Make free** the foundation (`T F`) of the fief with capital `XXX`, requested the same winter. | free |
| `W G KKK XXX NNN` | **Grant** the crown fief with capital `XXX` to the noble `NNN`, of any house (the king may serve himself). A crown fief is a fief whose house has no living noble left: it returns to the crown, is never assigned by default, and stays vacant until this order. `NNN` must respect the line of succession. | free |

---

<a id="rules-church"></a>

## 9. The Church

The map is divided into **bishoprics**, the same [regions](#rules-regions) as
the calamities.
The **papacy** is worth **1 influence point**; bishops and cardinals score no
points, but they bring votes and powers.

<a id="rules-candidacies"></a>

### The call to candidacies

Candidates are declared during the **call to candidacies**, the extra turn
inserted before winter ([section 1](#rules-seasons)), whose sheet holds only `K`
lines.

The conditions depend on the election:

- **Bishop**: a bishopric without a bishop opens an election as soon as **each
  of its villages and castles** (ruins included) is controlled or occupied by a
  player. The candidate is an unmarried, non-excommunicated man, free or
  hostage (not in the dungeon), who is not already a bishop.
- **Pope**: a **conclave** opens when the papal throne is empty and **at least 2
  cardinals** are in play. The candidate is a bishop or a cardinal, under the
  same conditions of celibacy, freedom and communion as for a bishop, and cannot
  be king.

| Order | Description | Cost |
|---|---|---|
| `K E NNN BBB` | **Candidacy** of the noble `NNN` for the bishopric whose seed village is `BBB`. | free |
| `K P NNN` | **Candidacy** of the noble `NNN`, a bishop or cardinal, for the conclave. | free |

One candidacy per player and per election. Candidacies are public and binding.

<a id="rules-vote"></a>

### The vote

All of a house's votes go to the **same candidate**, declared in the same
election, of its house or not.

- **Bishop**: a player weighs 1 vote per village or castle they control or occupy
  in the bishopric (2 for the seed village), plus 1 per bishop, 2 per cardinal,
  3 for the pope (only the highest title of each noble counts) and 1 per abbess
  of that bishopric. The best-placed candidate wins, if alone at the top.
  Otherwise, or if nobody declared, the seat stays vacant until the next winter.
- **Pope**: only cardinals vote, **one vote each**. The winner needs **more than
  half** of all cardinals, including those whose vote is suspended in the
  dungeon. Otherwise the papal throne stays vacant and the conclave is reassessed
  every winter.

| Order | Description | Cost |
|---|---|---|
| `V E NNN BBB` | **Vote** for the candidate `NNN` for the bishopric whose seed village is `BBB`. | free |
| `V P NNN` | **Vote** for the candidate `NNN` for the conclave. One of the player's cardinals carries the vote of each of their cardinals. | free |

Votes are public: the winter report gives, for each election, the votes of each
candidate and, for each house holding votes, the candidate it chose (or that it
did not vote).

A religious title is lost on death or through excommunication, never through
capture: a hostage bishop or cardinal keeps votes and powers, and in the dungeon
keeps them suspended.

<a id="rules-bishops"></a>

### <img src="/rules/icons/bishop.webp" width="28" alt=""> Bishops

- **Advantages**: 1 vote in elections, the royal one included (two bishops give
  the anointing). The tithe on their own bishopric, and the appeasement of
  revolts.
- **Constraints**: a bishop cannot marry while keeping the title. They score no
  influence point.

| Order | Description | Cost |
|---|---|---|
| `P DI HHH XXX` | **Tithe**: the Tax card played by the bishop `HHH` on their bishopric (`XXX` is its seed village) diverts the mill output of the bishopric to the player's capital ([section 10](#rules-bonus-cards)). | a Tax card |
| `P FQ HHH TER` · `P PQ HHH TER` | **Appease a revolt**: removes the rebel army from `TER`, through a free rite (a die roll, with a risk of death) or a paid, risk-free one ([section 10](#rules-bonus-cards)). | free · {{religion.appeasement_cost_base}} R for one rebel troop, double for each more |

<a id="rules-cardinals"></a>

### <img src="/rules/icons/cardinal.webp" width="28" alt=""> Cardinals

A **cardinal** is a promoted bishop: through a card or a purchase (see the
orders below). Each way has its own cap, set by the number of players.

- **Advantages**: 2 votes in bishop elections, and their vote alone gives the
  king's anointing. They vote in the conclave. They inquire, judge, and lay the
  tithe on any constituted bishopric (one that has a bishop).
- **Constraints**: the same celibacy as a bishop, and no influence point.

| Order | Description | Cost |
|---|---|---|
| `D N NNN CAR` | **Promote by the card**: the `CAR` card is played on a bishop `NNN`, yours or an opponent's, who is a cardinal at once (their votes count this winter). The deck holds only a few. | free |
| `N C NNN [R]` | **Promote by bid**, in winter: `NNN` is a bishop, yours or an opponent's. The bid `R` cannot be below the minimum price (which is the default). One bid per player and per winter, and a limited number of places: the highest bids take them (several players may target the same bishop: the highest bid wins it, the others fail at no cost; equal bids on the same bishop fail) and each winner pays their own bid; if equal bids contest the last place, they all fail at no cost. The title is conferred at the end of winter. | {{religion.cardinal_cost}} R min. |
| `Q HHH NNN` | **Inquire**: the hidden dignity of `NNN` is revealed to all players. The inquiry also reveals, to you alone, the commissioner of an assassination. One inquiry per cardinal and per winter. | 1 to 5 R depending on the target's rank |
| `J HHH NNN` | **Trial**: two distinct cardinals write the same order on the same target (one is not enough, even with the pope) and execute them. A cardinal carries only one trial per winter. Possible targets: an unmarried lady who carries a dignity, public or hidden (except the Abbess); an assassination commissioner; any other noble, but excommunicated beforehand by the pope. The king escapes it. | free |
| `P DI HHH XXX` | **Tithe** on any constituted bishopric. | a Tax card |

<a id="rules-pope"></a>

### <img src="/rules/icons/pope.webp" width="28" alt=""> The pope

- **Advantages**: the papacy is worth **1 influence point**, and 3 votes in bishop
  elections. The pope excommunicates, dissolves marriages, inquires, and their
  tithe applies to every constituted bishopric (a bishop's, then a cardinal's,
  take precedence over it).
- **Constraints**: they cannot marry or be king. They cannot excommunicate
  themselves, and their death ends all their excommunications.

| Order | Description | Cost |
|---|---|---|
| `X E NNN` · `X L NNN` | **Excommunicate** the noble `NNN`, or **lift** their excommunication. The excommunicated noble neither votes nor stands as a candidate; a bishop or cardinal loses the title. One per winter, and one excommunicated noble at a time per opposing player. | free |
| `X D NNN` | **Dissolve** a marriage, at a spouse's request: both players write the order, and the spouses are single again. | free |
| `Q HHH NNN` | **Inquire** (see the cardinal). | 1 to 5 R |
| `P DI HHH` | **Tithe** of every constituted bishopric, with no target. | a Tax card |

---

## 10. Special cards and calamities

Cards in hand are played in the **special cards** field, without a noble, in
spring, summer and autumn, and resolve before army orders. Drawing is described
in [section 1](#rules-hand).

The deck grows with the table. A season strikes at most one region out of
{{special_orders.slot_region_ratio}} (the map has one more region than players,
rounded up).

| Players | Bonus cards | Calamities | Deck | Calamities per season (max) |
|---|---|---|---|---|
{{special_orders.deck_rows}}

<a id="rules-calamities"></a>

### Calamities

| | Calamity | Effect on its region |
|---|---|---|
| <img src="/icons/reaper-scythe.svg" width="22" alt=""> | Plague | Divides armies by {{special_orders.effects.plague_army_divisor}} (one troop at least), and each noble present has a {{special_orders.effects.plague_noble_mortality_percentage}}% chance of dying. |
| <img src="/icons/raining.svg" width="22" alt=""> | Bad weather | Blocks moves leaving or entering the region (supports included, except an order allowed by a Tunnel); mills and villages produce nothing. |
| <img src="/icons/desert-skull.svg" width="22" alt=""> | Bad harvest | Removes terrain rations, seigneurial rent and occupation income. |

**The life cycle of a calamity.**

- **Set aside**: a calamity met while drawing is kept for the following year,
  within the slots of the year (three times the slots of a season); beyond that
  it is discarded. The first year therefore suffers no calamity.
- **Scheduling**: in winter, each calamity set aside receives, at random, a season
  of the following year that still has a free slot, and a region (never two
  calamities of the same type on the same region in the same season). A region
  can suffer several different calamities in the same season. The Astrologer,
  Witch and Enchantress dignities act at this moment (section 6).
- **Announcement**: at the start of each action turn, the calamities striking the
  season are public (type and region), so that you can cancel them with bonus
  cards. Those of later seasons stay unknown.

<a id="rules-bonus-cards"></a>

### Bonus cards

| | Card | Order | Effect |
|---|---|---|---|
| <img src="/icons/sun.svg" width="22" alt=""> | Fair weather | `P FW XXX` | Cancels bad weather; otherwise doubles the region's mill and village output. |
| <img src="/icons/wheat.svg" width="22" alt=""> | Abundant harvest | `P AH XXX` | Cancels a bad harvest; otherwise doubles the region's rations, seigneurial rent and occupation income. |
| <img src="/icons/uprising.svg" width="22" alt=""> | Revolt | `P RV TER` | Raises rebels, or turns a famished army (see below). |
| | Tax | `P TX …` / `P DI …` | Seigneurial tax, royal tax or tithe. |
| | Tunnel | `P SO …` | Frees a noble, or lets an attack, support or maneuver go through bad weather (an attack also ignores walls). |
| | Ambush | `P EM AAA BBB` | If the attack wins, captures a noble of the beaten army. |
| | Slaughter | `P BO AAA BBB` | The adversaries of the attack lose troops, whether it succeeds or not. |
| | Reinforcement | `P RF TER` | Adds {{special_orders.effects.reinforcement_troops}} troop(s) to the army on `TER`, yours, an opponent's or a neutral army. Free, applied before the orders resolve; ignores the troop cap. |
| | Assassination | `P AS HHH NNN` | Kills `NNN`, in secret. Also playable in winter. |
| | Justice | `P JU HHH` | Executes `HHH` if they commissioned an assassination. Also playable in winter. |

For Fair weather and Abundant harvest, `XXX` is the region's seed village.
The bonus applies only once per region and per season.

**Revolt.** It is played on a territory:

- whose region suffers a bad harvest;
- or whose fief (or bishopric) was taxed this season or the previous one;
- or whose region saw a lady executed by trial in the previous season.

Each card raises {{special_orders.effects.revolt_army_min_size}} to
{{special_orders.effects.revolt_army_max_size}} neutral rebel troops, who
attack the occupier, without support, at the same time as the other attacks
of the turn: the occupier defends with its strength and its defensive supports,
and the attack cuts the supports it gives from its territory. An occupier that
leaves the territory by attacking is not caught: the rebels settle there. If
the rebels win, the occupier is dislodged and retreats like any beaten army; if
they fail, they retreat themselves, or are destroyed when they have nowhere to
go.
Played on a **famished army**, the card raises no
rebels: if the rolls add up to the army's size, it turns neutral and its free
nobles die.

**Tax.** The same card has three uses:

- **Seigneurial tax** (`P TX XXX`, or `P TX HHH XXX` by the holder): doubles
  the seigneurial rent of one of your fiefs for the season.
- **Royal tax** (`P TX KKK XXX`, by the king): creates for you the same amount
  as the rent of a fief that is not yours.
- **Tithe** (`P DI HHH XXX`, or `P DI HHH` for the pope over every
  bishopric): diverts the bishopric's mill output to your capital. A bishop
  can only tithe their own bishopric; a cardinal can tithe any constituted
  bishopric, even another player's, whatever the lord of the fief that contains it
  says. However, if the bishopric's own bishop levies the tithe, they come
  before the cardinals. A tithe is always written `DI`, never `TX`. A bishopric without a bishop cannot be tithed.

Any tax makes the fief or bishopric eligible for Revolt for two seasons.

**Appeasement.** A cleric removes a rebel army, without a card, once per
season:

- `P FQ HHH TER`, the free rite, in their region: a d6 succeeds on 1 to 3,
  fails on 4 or 5, and kills the cleric on 6;
- `P PQ HHH TER`, the paid, risk-free appeasement:
  {{religion.appeasement_cost_base}}^size R, taken from your stocks at the start of
  the turn, before the other orders: what is left then is what the turn has to spend.

**Slaughter.** `P BO AAA BBB` designates the attack from `AAA` to `BBB`, yours
or that of another player's army; it needs no stake and no noble. Every
adversary of the attack, that is the defender and the other armies attacking
`BBB` (supporters and armies of the attacker's own house excluded), loses
troops before any retreat. Let `L` be the troops the attacking army loses to
its sacrifice (0 without a stake): if the attack wins, each adversary loses
`max(1, L)` troops; if it fails, status quo included, it loses
`max(1, ⌊L / 2⌋)`. Each additional Slaughter played on the same attack adds one
troop to the losses, which are capped at the size of the army. An army reduced
to zero is destroyed with no retreat and its free nobles are captured by the
attacking army, or die if that army has vanished in the same resolution; an
Ambush played on the same attack then has nothing to capture.

**Assassination and Justice.** An assassination is unsigned: only the
commissioner and those who investigate the victim or the commissioner know
the culprit. Justice only strikes the guilty: played on an innocent, it is
lost.

**Rumors.** The report hints, without naming anyone, at a few of the cards
(special orders, nobles, dignities) going around in players' hands: as many
rumors as there are players, give or take one, drawn at random for each player
every turn, always joined by the one about calamities.

---

<a id="rules-victory"></a>

## 11. End of game and victory

![The scores panel and each player's goal](/rules/en/scores.webp)

**Influence.** Your influence score is the sum of:

- your **titles**: 1 point per fief (vacant ones included), 1 for the crown
  and 1 for the papacy;
- your **influence marriages**: the titles held by the spouse of each house allied to
  you by a secondary marriage;
- your **hostages**: the titles held by each noble you keep hostage. A noble
  counts only once for a given house: the spouse of a house that you hold
  hostage brings you their titles only once. A noble thrown in the dungeon
  brings you nothing: prestige requires treating your hostages well;
- your **head ally's** influence, if you have one: the two of you then count
  as a single player, and a noble brings its titles only once to the pair.

Dignities, bishoprics, cardinalates, territories, armies and resources score
nothing.

**Goal.** It depends on the number of players, and is shown in the scores
panel.

| Players | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---:|---:|---:|---:|---:|---:|---:|
| Alone | 4 | 6 | 8 | 10 | 12 | 14 | 16 |
| In a head alliance | — | 8 | 10 | 12 | 15 | 17 | 20 |

**End of game.** The goals are checked only when winter begins, before any
winter event (marriages, elections...): houses can thus react to a sufficient
score (assassination, marriage, bastardy, conquest...) during the preceding
seasons. The game stops when, at the start of winter:

- a player without a head alliance reaches the solo goal;
- or an allied couple together reaches the alliance goal.

It also stops after the turn in which:

- only one player is left;
- or the last year has been played. The best score then wins.

**Victory.** The winner, or the winning couple, earns a **major victory**.
Among the houses linked to the winner by marriages (a marriage with a
bastard does not count), the one with the
strongest link earns a **minor victory**, unless there is a tie. The others
fail. Ties are broken by solo victory first, then score, the crown and the
number of territories. Players still tied win together. A game where nobody
holds a title has no winner.

**Elimination.** A player with no fief, no capital and no army left is
eliminated. Nobles alone do not keep a player in the game.

---

## 12. Messages between houses

The game chat lets houses write to one another without going through orders.
It exists in online games only: it is absent in hotseat.

- **Channels.** The **public room** gathers every house. A **private
  conversation** links two houses, and each pair of houses has just one;
  there are no groups. You can open a new conversation with any house still
  in play, and keep the existing ones even if the other house is eliminated.
  An eliminated player can still write.
- **The call to candidacies.** It is a turn like any other for the chat, which
  stays open.
- **Signature.** Each message is signed with the name of your house, with its
  crest and colour. Your account never appears.
- **Who reads what.** Everyone reads the public room. A private conversation
  is read only by its two houses. The **host who plays no house**, the
  observer, reads the room and every private conversation, and can view the
  game as any house, as that house sees it. The observer may also decide to act
  in the name of a house: its orders and messages then appear as the house's own.
  If you play in a game, know that what you write in private can be read by that
  host. A host who plays a house reads like everyone else.
- **History and unread.** History is kept; the latest 50 messages are shown,
  and you can load older ones. In the channel list, each channel with unread
  messages carries a badge in the colours of the house that wrote them, one
  per house when they come from several; the channel on display also signals
  the unread messages of the other channels. A channel whose last message
  comes from another house, with no reply from yours, is marked "awaiting your
  reply" with a distinct indicator; the "Acknowledged" button removes that
  marker without replying, and a new message from another house brings it
  back. When you open the chat, unread channels come first, then channels
  awaiting your reply: if only one channel (the public room included) is
  concerned at the first non-empty level, it is shown straight away; otherwise
  the public room is. Separators ("Spring 1011") mark
  the turns.
- **Limits.** A message holds 500 characters at most, and you can send one per
  second. A longer text, up to 4,000 characters, is split and sent piece by
  piece; you can cancel it while it is being sent.
- **Independent of orders.** Sending a message seals nothing and does not
  change the state of your orders: your orders remain to be sealed separately.
- **Email notifications.** In your profile, you can ask for an email at every
  new turn, for private messages and for the public room. These emails never
  contain the message: they point you to the game, and only one is sent per
  game until you have read your messages again.
- **Discord announcements.** The host of the game can plug in a Discord
  webhook: the game then announces every new turn and, at most every 5
  minutes, a message of the public room. When that is the case, a notice tells
  every player: the name of the game and the turn number are sent to Discord,
  never a message, an author or an order, and private messages are never
  announced.

---

## 13. Lobby, map vote and house names

An online game starts in a **lobby**. It has no map and no houses while a seat
is still free: the lobby shows how many players have arrived ("2/4 players
joined"). The creator holds a seat from the start and confirms their own house
name and vote with a button: the game starts once the last seat is taken and the
creator has confirmed.

- **The map vote.** Each player is shown candidate maps (three), drawn for the
  number of players of the game, and can **rank** them by preference. When the
  game starts, the votes are counted: the best-ranked map earns the most
  points (the last rank earns none), and the map with the most points becomes
  the map of the game. A tie is settled by a draw fixed by the game id; if
  nobody voted, the first candidate wins. A player who ranks nothing does not
  vote. Your ranking stays private, and you can change it until the game
  starts. If the creator imposes a seed, there is no vote.
- **The rhythm.** If there is one, the lobby and the invitation screen state it
  in plain words (for example "Every day at 18:00 (Europe/Paris)"). The first
  deadline only starts running once the game has begun.
- **Before you join.** On the invitation screen you see the candidate maps and can already rank them and choose the name of your house: these choices count even if you are the last to arrive. You do not vote if you leave the maps in the order shown.
- **Your house name.** You choose the family name of your house in the lobby.
  It is free until your house seals its first orders in the game, including
  after the game has started, then it is locked. Without a chosen name, your
  house takes the name of your profile (or its placeholder name `P1`, `P2`,
  and so on in an incognito game). It must differ from every other house's
  name, and every player sees it: a change made once the game has started is
  announced in the public chat room.
- **Your account.** The name of your profile is distinct from the name of your
  house: changing it renames no house. It is shown beside your house name in
  the list of players.
- **The arms of your house.** Each house bears a colored field (the tincture),
  a geometric piece (bend, fess, cross, lozenge...) and, if it wishes, a
  figure (lion, eagle, tower...) drawn on its shield. In the lobby you enter
  your preferences: for the tinctures and for the pieces, a
  ranked list from the most to the least wanted, a last-resort list (what you
  would rather avoid) and indifference for everything else; then a piece color (gold, silver or one of the
  tinctures), a single figure among twenty-two and the color of that figure
  (gold, silver or one of the tinctures). "No piece" and "no figure" are possible choices, and
  entering nothing means "no preference". A tincture and a piece belong to a
  single house, and only one house may have no piece; several houses may,
  however, bear the same figure, the same piece color or the same figure
  color. Nothing is decided first come, first served: when the game starts,
  everyone's preferences are compared. A tincture or a piece goes to the house
  that ranked it best; if several ranked it equally, a draw fixed by the game
  id breaks the tie. Nobody can take a value from a house that ranked it
  higher: an indifferent house never gets a value another house ranked as long
  as another value is free. If the values you ranked are taken, you receive an
  indifferent value (drawn among the free ones) and, only if nothing else is
  free, a last-resort value; "no piece" is only given to you if you named it.
  The figure you chose is always yours, and if you chose nothing, the draw gives
  you one (never "no figure": you have to choose it). Your piece and figure colors
  are yours too, unless one is the color of the field your house receives: it
  then takes the metal that contrasts with the field. Your preferences stay private and you
  can change them until the game starts. Without a choice from you, the metal
  of the piece and of the figure (gold or silver) follows from the color of
  the field. The piece also tells your house
  apart for a color-blind player: it appears on armies and nobles, whereas the
  figure only adorns the shield.
- **The houses.** When the game starts, the map is generated from the chosen
  seed and each house receives its starting territory and its arms.

### Incognito games

The creator of an online game can make it **incognito**.

- **No account names.** The name of your profile never appears in the game:
  only house names are visible.
- **Houses are drawn at random.** When the game starts, the players are
  spread at random over the houses; the order in which players arrived does
  not influence the draw. A house without a chosen name carries its
  placeholder name (`P1`, `P2`, and so on).

---

<a id="rules-action-orders"></a>

## Appendix A — Order cheat sheet

`XXX`, `YYY`, `ZZZ` are territories; `NNN`, `HHH` are nobles; `CCC` is a
card. Army orders are free.

**Army chains** (spring, summer, autumn)

| Syntax | Order |
|---|---|
| `XXX A YYY` | Attack or move to a territory across a plain border |
| `XXX A YYY n` | Attack with a sacrifice of `n` troops |
| `XXX S YYY` | Defensive support of the army on `YYY` |
| `XXX S YYY - ZZZ` | Offensive support of the attack `YYY` → `ZZZ` |
| `XXX M DEST1 DEST2 …` | Maneuver: `DEST` = `TER`, `TER/N` or `TER+`, then `*` or `*NNN` to send nobles there |
| `P XXX` | Pillage |
| `XXX T YYY N` | Transfer of `N` R |
| `( … )` | Loop line: stays on its order until it is done |

**Noble cards** (any season)

| Syntax | Order |
|---|---|
| `R N CCC XXX [EON]` | Recruit the noble of card `CCC` on `XXX` (with `EON`: the lady `CCC` appears under a male identity) |
| `C N HHH CCC` | `HHH` claims `CCC`'s titles (`CLM` card) |
| `D N NNN CCC` | Grant dignity `CCC` to `NNN` (`ABB` also takes a region) |

**Special cards** (spring, summer, autumn)

| Syntax | Card |
|---|---|
| `T N` | Draw a noble card (once per turn, hand not full) |
| `D C KIND` · `D C CCC` | Discard a special card · a noble or dignity card from your hand |
| `P FW XXX` · `P AH XXX` | Fair weather · Abundant harvest, on a region's seed village |
| `P RV TER` | Revolt |
| `P TX XXX` · `P TX HHH XXX` · `P TX KKK XXX` | Seigneurial tax · by the holder · royal tax |
| `P DI HHH XXX` · `P DI HHH` | Tithe on a bishopric · the pope's tithe |
| `P FQ HHH TER` · `P PQ HHH TER` | Appeasement: free rite · paid |
| `P SO NNN` · `P SO AAA - BBB` | Tunnel: escape · order that goes through bad weather |
| `P EM AAA BBB` | Ambush |
| `P BO AAA BBB` | Slaughter |
| `P RF TER` | Reinforcement |
| `P AS HHH NNN` | Assassination (also in winter) |
| `P JU HHH` | Justice (also in winter) |

---

<a id="rules-winter-orders"></a>

## Appendix B — Winter orders

| Syntax | Order | Main condition | Cost |
|---|---|---|---|
| `R N CCC XXX [EON]` | Recruit a noble | castle or village of yours, with one of your armies; `EON`: a lady and the `EON` card in hand | 0 |
| `C N HHH CCC` | Claim | `CLM` card; `HHH` recruited during a marriage with `CCC` | 0 |
| `D N NNN CCC` | Grant a dignity | card in hand | 0 |
| `R T XXX` | Recruit a troop | one of your free nobles on `XXX` or next to it | {{costs.troop}} |
| `D T XXX` | Dismiss a troop of the army on `XXX` | one of your armies on `XXX`, which keeps one troop if a free noble leads it | 0 |
| `C M XXX` | new: empty territory next to a castle or village; level 3 at most | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} |
| `C C XXX` | Castle, or fortify a village | — | {{costs.castle}} |
| `C D XXX` | Supply depot | — | {{costs.supply_depot}} |
| `E C XXX` | Designate your capital | one of your castles | 0 |
| `G XXX YYY N` | Send R to another player | from your castle or village to theirs | 0 |
| `O N NNN` · `P N NNN` | Prisoner as hostage · in the dungeon | a prisoner you hold | 0 |
| `H N NNN XXX [O\|P]` | Hand a noble to another player's army | your noble, or a prisoner you hold | 0 |
| `T F NNN XXX YYY ZZZ…` | Found a fief | 3 or more contiguous territories of yours, capital with a castle | {{costs.fief_per_territory}} / territory |
| `T A NNN XXX` | Assign a vacant fief | — | 0 |
| `T X NNN XXX YYY` | Annex `YYY` to fief `XXX` | `YYY` adjacent, held by your army; the king's consent if it belongs to another fief | {{costs.annex_per_territory}} |
| `T R NNN XXX` | Raise the fief one rank | once per winter, no higher than duchy | {{costs.rank_per_territory}} / territory |
| `T C HHH` | Renounce heir `HHH`'s Claim | `HHH` holds a Claim of yours | 0 |
| `T D NNN XXX` | Renounce `NNN`'s exiled or usurped title on fief `XXX` | `NNN` holds that title | 0 |
| `M N NNN MMM` | Marriage | matching order from the other player | 0 |
| `W X` · `W R` · `W F` · `W G` | Royal orders | king or regent | 0 |
| `K R NNN` | Candidacy for the throne (call to candidacies) | vacant throne | 0 |
| `K E NNN BBB` | Candidacy for a bishopric (call to candidacies) | vacant bishopric | 0 |
| `K P NNN` | Candidacy in the conclave (call to candidacies) | at least 2 cardinals | 0 |
| `V R NNN` · `V E NNN BBB` · `V P NNN` | Vote for a declared candidate (throne, bishopric, conclave) | open election | 0 |
| `N C NNN [R]` | Bid to promote a bishop to cardinal | bid `R` (optional) | {{religion.cardinal_cost}} min. |
| `X E NNN` · `X L NNN` | Excommunicate · lift the excommunication | pope | 0 |
| `X D NNN` | Dissolve a marriage | pope and a spouse's request | 0 |
| `Q HHH NNN` | Inquiry | cardinal or pope, one per winter | 1 to 5 |
| `J HHH NNN` | Trial | two cardinals on the same target | 0 |
| `D A NNN CAL` | Strike off an announced calamity | Astrologer, one ritual per noble and per winter | 0 |
| `D S NNN CAL` | Witch's ritual | one ritual per noble and per winter | 0 |
| `D E NNN CAL` | Enchantress's ritual | one ritual per noble and per winter | 0 |

**Resolution order.** Each step sees the outcome of the previous ones:

1. the state is frozen: a seat freed this winter is only elected next
   winter; the registry of elections is frozen as early as the call to
   candidacies, when there is one;
2. excommunications and lifts;
3. royal orders, then management (investments, cardinal purchases, noble
   cards);
4. inquiries and filing of trials;
5. marriage dissolutions;
6. marriages;
7. elections: the candidacies of the call are checked again, then votes for
   the bishoprics, the conclave and the throne, in that order;
8. investiture of the elected;
9. end of winter: hands, vacant fiefs, stock repatriation, handout and
   conservation, prosperity;
10. trial judgments, then Assassination and Justice.

Within a step, players go in the order of their number, and your orders in
the order of your sheet.

---

<a id="rules-edge-cases"></a>

## Appendix C — Edge cases

<a id="rules-sealing"></a>

### Sealing your orders

Your house's orders have three states, visible to every player, house by
house:

| State | Meaning |
|---|---|
| **Pending** | you have recorded and sealed nothing this turn |
| **Sketched** | a sketch is saved on the server; you find it again after a refresh or from another device |
| **Sealed** | your orders are sealed: only sealed orders are read by the resolution and count to say your house has played |

- **Save the sketch** keeps your orders as they are, even incomplete or
  invalid, without checking anything. Nothing is saved automatically.
- **Seal the orders** checks them: an error gets them refused whole (see
  section 2). You can seal again over orders that are already sealed.
- **Break the seal** turns your sealed orders back into an intact sketch
  until the turn is resolved and, if the game has a rhythm, until its deadline
  has passed: the resolution does not read them until you seal them again.
- Only you read the content of your sketch; the other players see only the
  state of your house.
- When the turn is resolved, unsealed sketches are discarded. If the host
  triggers the resolution before everyone has sealed, or if the deadline of the
  turn arrives, your sketch is sealed for you, but only with its valid lines: an
  invalid chain is discarded whole, an invalid line of your winter sheet or of
  your special orders is discarded alone. If nothing valid remains, or if you
  recorded nothing (Pending), your house plays with no orders this turn.
  Whatever is set aside appears in the turn report, as an error, in an "Orders
  set aside" block that only your house reads: each chain or line set aside with
  the reason, or your whole sketch if nothing could be read. The report also
  names, for every player, the houses that had no sealed orders when the turn
  was resolved ("No orders this turn"); their orders were not read.

**The rhythm of the game.** The creator can give the game a rhythm, which every
player knows from the invitation. In every case, a turn is resolved as soon
as all houses have sealed, and the host can force the resolution at any time.
Without a rhythm, the game has no deadline. With a rhythm, each turn has a
**deadline**, shown to everyone with the time left:

- **Daily**: a fixed time (for example 18:00, in the creator's time zone),
  every 1 to 7 days. The deadline is the next occurrence of that time. If a
  turn is resolved before its deadline (everyone sealed, or the host
  resolved), and for the first turn of the game, the next occurrence is
  skipped: the deadline of the following turn is the one after it.
- **Sliding**: a maximum duration per turn, from 1 hour to 30 days, counted
  from the start of the turn.

At the deadline, the resolution is forced: sketches are sealed in place of their authors, Pending houses
play with no orders, then the server resolves the turn, with nobody needing to
be connected. If all houses seal before the deadline, the turn is resolved at
once. Once the deadline has passed, the automatic resolution is engaged (the
interface says so): you cannot save the sketch, seal the orders or break
the seal.

### Chains and orders

- **Offensive support of one of your armies.** If it opens the chain, your
  supported army must have the announced attack as its current order.
- **Supporting another player's army.** It is only recalled by a note, unless
  you can read its chain because one of its nobles is your hostage: the
  support is then judged as for your own armies.
- <a id="rules-support-cut-details"></a>**Cut support.** An attack cuts a support as soon as it targets the
  supporting army, even if it fails, unless it comes from the supported
  territory (`YYY` for a defensive support, `ZZZ` for an offensive one). Only
  another player's attack cuts: an attack from your own army does not cut the
  support, unless it dislodges the supporting army.
- **Looping supports.** `(XXX S YYY)` does not stop on a failure. A defensive
  support stays active while the supported army is on `YYY`, even if it is cut,
  has no effect or the weather is bad, and the chain moves on to the next order
  as soon as the supported army has left `YYY` (moved away, dislodged or
  destroyed). A looping offensive support waits for the supported attack until
  it succeeds, or until there is no longer an army on `YYY`. If `YYY` is empty
  from the start, the chain moves on to the next order at once.
- **Defensive support.** Any army that does not leave its territory receives
  it, including an army maneuvering in place, supporting, pillaging or with No Orders. An
  army that attacks gives it up, even if its attack fails.
- <a id="rules-self-capture"></a>**Self-capture.** An army can attack your own empty castle to move in,
  without the castle's defense pushing it back.
- <a id="rules-transfers"></a>**Transfer.** The recipient is an active castle or village, a supply depot,
  or the army of another owner (player or neutral); your own armies and
  territories are refused. Out of range, the order is invalid. An army that is neither the sender's nor the recipient's and holds a
  territory on the path intercepts the convoy: the R are dropped on the first
  territory so held. The amount is capped at
  the supply cost of an army of that size (section 4). As a loop, a short stock
  sends what is left and ends the order.
- <a id="rules-weather-chains"></a>**Bad weather.** A move blocked by bad weather does not break the chain:
  the line waits for the next season. A Tunnel
  (`P SO AAA - BBB`) lets the attack, support or maneuver from `AAA` to `BBB`
  go through, whatever the weather.

<a id="rules-maneuver"></a>

### Maneuvers

`XXX M DEST [DEST …]`, where `DEST` is written `TER`,
`TER/N` or `TER+`, optionally followed by `*NNN` (one noble) or `*` (all
remaining nobles). `TER` is a neighbor of `XXX` across a plain border, a marsh or a lake, or equal to `XXX`. A bare `TER`
means `TER/1`, `TER/N` sends `N` troops (`N ≥ 1`), `TER+` sends all the
troops not assigned to the other destinations. Only one `+` is allowed, on
the last destination. Unassigned troops stay behind when there is no `+`; a
repeated destination adds up its troops (`YYY/2 YYY` = `YYY/3`). Examples:

| Order | Effect |
|---|---|
| `BRI M ATL+` | The whole army leaves for ATL. |
| `BRI M ATL/2` | Two troops leave for ATL, the rest stays. |
| `BRI M ATL/2 BRI+` | Same, and the chain stays with the rest. |
| `BRI M ATL/2*HUG NOR+` | HUG leaves with the two troops sent to ATL; the rest, with the chain, goes to NOR. |

- <a id="rules-maneuver-combat"></a>*Strength during the turn.* The order is planned at the start of the turn:
  the troops that stay make up the army's strength for the whole turn
  (defense, defensive supports received, the `+1` command bonus only if a
  noble stays). Departing troops have no effect on combat. An army that
  leaves entirely has no troops of its own to defend with, but the defensive
  supports it receives still apply, so supporters can cover the territory
  while the army redeploys; without support only a castle's fixed bonus
  defends it, and keeping one troop (`BRI M BRI/1 ATL+`) also gives it a
  defender. It neither attacks nor supports. A dislodged army retreats whole and does not maneuver. An attack
  on the starting territory does not cancel the maneuver.
- *Arrival.* At the end of the turn, after retreats, the groups arrive
  simultaneously. An empty, uncontested territory receives the group, which
  settles there. A territory held by an allied army (including one that just
  defended or the winning allied attacker) merges the group with it. A
  territory held by the enemy, taken by an enemy attacker, or empty but
  contested sends the group back to its starting territory. Groups of
  different owners heading for the same empty territory do not arrive; from
  the same owner they stack. Reinforcements that reach an army that is
  maneuvering do not leave with it.
- *Nobles.* Unassigned nobles follow the group that carries the chain;
  `*NNN` and `*` send them elsewhere. A noble assigned to a group that does
  not arrive stays with the troops on the origin; if no troop stays, it
  follows the group that carries the chain (otherwise the last group to
  arrive): a noble never stays alone on an empty territory.
- *On the map.* Each group is a trail of footprints, replaced by a boat where the
  route crosses a lake; the expected turn is in a badge. Two marks say what
  travels with it:
  <img src="/icons/intent-nobles.svg" width="22" alt="pawn"> the nobles that go with this group (their code is written beside it, `*` for "all the remaining ones") and
  <img src="/icons/intent-chain.svg" width="22" alt="sheet"> the chain's order sheet, which follows the group of the last listed destination.
  The nobles you do not name travel with that sheet, unless a `*` takes them all.

  ![XXX M YYY/2*HUG ZZZ+: 2 troops and HUG to YYY, the rest and the order sheet to ZZZ](/rules/maneuver-example.svg)

  Here `XXX M YYY/2*HUG ZZZ+` sends 2 troops and HUG to YYY; the other 4
  troops and the order sheet go to ZZZ.
- *Chain.* It follows the group of the last listed destination (not
  necessarily the last to arrive); if that group does not arrive or gets no
  troop, the chain is dropped. `M` need not be the last order of the chain.
  When a maneuver chain meets another chain (allied host army, converging
  groups) and at least one of them has orders left for the next turn, only
  the most recently emitted chain continues; if both were emitted the same
  turn, both are cancelled. The report mentions the dropping of a chain that
  still had orders.
- *Loop.* `(XXX M …)` rewrites the order each season: destinations already
  carried out disappear, `+` is recomputed from the current size, and the
  chain stays on the original army until every group is delivered (a `+`
  with no troop left counts as done), then follows the last group. If `YYY/2`
  is delivered and `ZZZ+` is not, next season the order becomes `XXX M ZZZ+`.
- *Bad weather.* A starting army in a hit region makes the order invalid
  (the chain waits); groups whose destination is hit are dropped; if none
  is left, the order is invalid. A Tunnel `P SO XXX - YYY` lets the destination
  `YYY` through even if `XXX` or `YYY` is hit.

### Combat

- An attack on a territory held by your army is a combat like any other.
- <a id="rules-failed-attack"></a>A repelled attack still blocks its destination, unless it lost a
  head-to-head.
- A ruined castle gives no defense, even as a fief capital.
- **Sacrifice.** A stake larger than the size of the army is cut to that size,
  with a warning.

<a id="rules-retreats"></a>

### Retreats

- On a tie within a category, the territory nearest to one of your castles or
  villages wins, then the lowest trigram.
- A host army must be yours and must not have been dislodged. It gains
  `N − 1` troops (or 1 if `N = 1`).
- The attacker's starting territory is always excluded. A fief or capital
  castle, whoever owns it, blocks a retreat; an inert castle (outside a fief
  and not a capital) does not.
- Two armies with no other way out than the same empty territory are
  destroyed if they have different owners. Otherwise the first (origin
  territory with the lowest trigram) occupies the territory and the others
  merge into it with the friendly merge rule: `N − 1` troops (or 1 if
  `N = 1`).

<a id="rules-supply-details"></a>

### Supply

- Your sources' reserve serves the nearest armies first, then the smallest.
  An army the reserve cannot cover takes just enough to feed its value `s`,
  and leaves the rest to the next ones.
- Without a capital, each territory pays its occupation income to the nearest castle,
  otherwise to the nearest village.
- A neutral mill feeds the nearest neutral village or castle (the
  village at equal distance), otherwise produces on its own territory. The army that takes
  a mill or a village finds that stock.
- A mill's "nearest" distance counts steps along passable paths, up to {{supply_range}} territories; an enemy army blocks
  the way, except on the destination itself. A village always comes before a castle; between two of the
  same kind, the smallest trigram wins.
- Upgrading a mill is paid first from its own stock, then from the nearest
  stocks.
- Stocks outside castles, villages, mills and depots are lost at the end of
  winter.
- **Prosperity**: each foundation renovates a ruined village, otherwise
  founds a village on the nearest free territory, otherwise turns a depot
  into a village, otherwise raises a village one level. Foundations start from
  the territories that lost the most; the search looks first inside a fief of
  the origin territory's controller, then in their land, then anywhere. The
  village belongs to whoever controls its territory, not necessarily the player
  whose loss triggered it.

<a id="rules-ruins"></a>

### Ruins and capitals

- `C C` on a ruined castle rebuilds it. On any other ruin, any building
  replaces it.
- The ruined castle of a fief capital remains the capital: the fief holds,
  without defense, and only `C C` can be built there.
- A famished army that pillages its territory can bring a fief capital to
  ruin.

### Nobles, titles and dignities

<a id="rules-claims-details"></a>

- **Claims**: an heir carries only one claim, and a bastard cannot be an heir.
  Claims stack, ranked by age. A claim on a usurper has no effect on that fief;
  a claim on the exile applies at the exile's death: the heir becomes the new
  exile. Without a fief or a living heir, claims lapse. When the holder of an
  ordinary fief dies, the heir becomes the holder if the capital has no army,
  holds an army without a free noble, or holds an army of the heir's own house.
<a id="rules-usurpation"></a>

- **Usurpation**: it only lasts while both the usurper and the exile live. If the
  usurper dies, the exile recovers the title and the fief returns to its owner.
  If the exile dies, the usurper becomes the official holder, unless a claim
  targets the exile. If both belong to the same player, retaking the capital
  changes nothing: only the death of one of them, or `T D`, settles it. If a third player
  conquers a usurped fief, the usurper loses everything and the original exile
  stays exiled. If both die together, the fief is vacant and keeps its owner,
  with no claim served; deaths settled at different moments apply one after the
  other.
- <a id="rules-bastard-details"></a>**Bastard**: they only receive a new fief if they are the last of your
  line. A bastard card played on an heir cancels their Claim.
- **Dignities**: their bonuses are suspended in the dungeon. A hostage lady
  keeps them, and her captor also benefits from the passive bonuses.
- <a id="rules-masks"></a>**D'Éon**: recruited with the lady's card, she appears as a man.
  Once unmasked (by capture, inquiry, or a Claim
  targeting her marriage), she is excommunicated ex officio.
- <a id="rules-sorceress"></a>**Witch**: `D S NNN CAL` makes the first calamity of kind `CAL` (`PE`,
  `MT` or `FA`) drawn this winter strike her region; she acts even from a
  dungeon. Once unmasked, she is excommunicated.
- <a id="rules-enchantress"></a>**Enchantress**: `D E NNN CAL` keeps the first calamity of kind `CAL` drawn
  this winter away from her region; she acts even from a dungeon. If the Witch
  targets the same region and kind, the Witch wins. Once unmasked, she is
  excommunicated.
- <a id="rules-queen"></a>**Queen and regent**: the queen is the king's wife. She keeps her title as
  a widow, and loses it if she remarries. As regent, she issues the royal
  orders and the royal tax.
- <a id="rules-crown-fief"></a>**Crown fief**: a fief whose player has no noble left passes to the crown,
  if there is a king. Only `W G` grants it.
- **Marriage and elections**: a married noble cannot become bishop or pope.
  He can become king.
- **Inquiry on a dead noble**: it costs the price of the title they held at
  death.

<a id="rules-card-details"></a>

### Cards

- Two identical cards on the same region: the first cancels the calamity,
  the second applies the bonus. Any further ones are lost.
- Two taxes on the same fief do not stack; the lord's tax comes before the
  royal tax. If the taxed capital falls during the season, the tax is
  cancelled.
- Competing tithes: the bishop comes before the cardinals, who come before
  the pope. Several cardinals share the output.
- Cancelled revolt: if an Abundant harvest cancels the bad harvest, pending
  revolts are cancelled and the card comes back.
- Neutral armies lose one troop each season their territory does not feed
  them.
- Tunnel (escape): the noble reappears free on your capital, otherwise on
  your castle with the lowest code.
- Tunnel (`P SO AAA - BBB`): the attack `AAA A BBB`, the support `AAA S BBB` or
  `AAA S ZZZ - BBB`, or the maneuver `AAA M BBB …` go through bad weather,
  whatever the weather on `AAA` and `BBB`. The other parts of the order keep
  their conditions: a support origin `ZZZ` under bad weather stops it unless a
  tunnel allows `ZZZ A BBB`, and another maneuver destination under bad
  weather gets no troops.
- Ambush: the captured noble is the first in line of succession among those
  of the beaten army.
- Reinforcement: refused, and the card is kept, if `TER` holds no army.
  Troops above the cap are demobilized at the next winter.
- Card resolution order: Tunnel, then Assassination, then Justice.

---

<a id="rules-worked-example"></a>

## Appendix D — A turn, start to finish

**The situation.** Hugues holds ROS, his capital, with 2 troops and his noble
HUG, and FOU, with 1 troop and his noble ODA. Brune holds ATL with 2 troops
and her noble MIA. NOR is empty.

<svg viewBox="0 0 540 280" width="100%" role="img" aria-label="ROS and FOU (Hugues) are adjacent to ATL (Brune), itself adjacent to NOR (no controller, empty)" style="max-width:480px;margin:16px auto;display:block;font-family:system-ui,sans-serif">
  <line x1="90" y1="70" x2="300" y2="130" stroke="#b7a786" stroke-width="2"/>
  <line x1="90" y1="190" x2="300" y2="130" stroke="#b7a786" stroke-width="2"/>
  <line x1="300" y1="130" x2="460" y2="130" stroke="#b7a786" stroke-width="2"/>
  <circle cx="90" cy="70" r="30" fill="#f3ead9" stroke="#3f6b52" stroke-width="3"/>
  <text x="90" y="76" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">ROS</text>
  <text x="90" y="114" text-anchor="middle" font-size="11" fill="#3f6b52">Hugues's capital</text>
  <text x="90" y="128" text-anchor="middle" font-size="11" fill="#594b3c">2 troops · HUG</text>
  <circle cx="90" cy="190" r="30" fill="#f3ead9" stroke="#3f6b52" stroke-width="3"/>
  <text x="90" y="196" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">FOU</text>
  <text x="90" y="234" text-anchor="middle" font-size="11" fill="#3f6b52">Hugues's garrison</text>
  <text x="90" y="248" text-anchor="middle" font-size="11" fill="#594b3c">1 troop · ODA</text>
  <circle cx="300" cy="130" r="30" fill="#f3ead9" stroke="#3a5a8c" stroke-width="3"/>
  <text x="300" y="136" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">ATL</text>
  <text x="300" y="174" text-anchor="middle" font-size="11" fill="#3a5a8c">held by Brune</text>
  <text x="300" y="188" text-anchor="middle" font-size="11" fill="#594b3c">2 troops · MIA</text>
  <circle cx="460" cy="130" r="30" fill="#f8f0e2" stroke="#3a5a8c" stroke-width="2" stroke-dasharray="4 3"/>
  <text x="460" y="136" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">NOR</text>
  <text x="460" y="174" text-anchor="middle" font-size="11" fill="#3a5a8c">no controller</text>
  <text x="460" y="188" text-anchor="middle" font-size="11" fill="#594b3c">empty</text>
</svg>

**What Hugues writes.** His two nobles each issue a chain:

```text
HUG
ROS A ATL        # attack ATL from ROS
```

```text
ODA
FOU S ROS - ATL  # support the attack ROS -> ATL
```

**What Brune writes.** Nothing: her army has No Orders, but it defends
normally.

**The resolution.** The attack weighs 2 troops + 1 noble = 3, plus 1 for FOU's support
(a supporting army's noble adds nothing), for 4, against 2 + 1 = 3 in
defense. Hugues
enters ATL. Brune's army falls back to NOR, an empty territory that was not
attacked, and MIA follows it.

**The report.** Brune, who fought, sees the details: 4 against 3, with FOU's
support. An outside player only sees that ATL changed hands.

---

*Crown & Borough draws on [Fief](https://boardgamegeek.com/boardgame/107704/fief)
for its feudal setting and on [Diplomacy](https://boardgamegeek.com/boardgame/483/diplomacy)
for its simultaneous orders and supports.*
