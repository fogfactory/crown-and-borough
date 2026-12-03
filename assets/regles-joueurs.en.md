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
- **A big army is very expensive.** Its food cost doubles with every extra
  troop, and an army cut off from its supply goes famished.
- **Three seasons of movement, one of management.** Spring, summer and
  autumn: you move and fight. Winter: you build, found, marry and elect.
- **Marriage opens a victory for two.** A head marriage joins two houses,
  which win together.

---

## 1. A year in four seasons

The number of years in a game is set when it is created. Each year has four
turns: **spring, summer, autumn** (the action seasons) and **winter**.

**Setup.** Each player starts with:

- a **capital**: a castle on a non-mountain territory, with
  {{starting_resources}} R in stock and an army of {{starting_troops}}
  troops;
- {{starting_nobles}} free nobles;
- {{starting_outposts}} one-troop outposts on neighboring territories.

**An action season** goes like this:

1. you give your orders through your nobles, and play your cards;
2. maneuvers and combats are resolved for everyone at the same time, dirty
   tricks included;
3. territory control is updated;
4. income and army supply are computed on these final positions;
5. you find your turn report at the start of the next season.

When you are done, you **seal** your orders. The turn is resolved as soon as
every player has sealed theirs (the host can also force the resolution).
[Details in appendix C](#rules-sealing).

**Winter** is a management season: no moves, no combat. You invest, make
various purchases, draw cards, marry your nobles, and this is where elections
(bishops, pope, king) take place. See [section 5](#rules-winter).

**What is public, what is secret.** The map, armies, stocks, infrastructure
and noble positions are visible to everyone. Your **intentions** stay
secret: others see only the outcome. But some games of power — hostages,
spies… — can hand others what you thought only you knew.

> [Appendix D](#rules-worked-example) walks through a full turn on an example.

### Reading the map

![Terrains and borders of the map](/rules/en/map-reading.webp)

*Plain (GPN, PPR), forest (CHB, BPP), hill (RVN), mountain (CMB), swamp (BRD, MRY). Dotted lines can be crossed; chains of icons (reeds between CHB and BRD, a ridge between GPN and CLP, peaks between CMB and RSE) cannot.*

- **A territory** bears the name of a town and a three-letter code, its
  trigram (`ROS`, `BOI`…), which orders use.
- **Terrain** is read from the symbols drawn on the territory: grass tufts for
  **plain**, trees for **forest**, arcs for **hill**, peaks for **mountain**,
  reeds for **swamp**. It feeds the army standing there (section 4).
- **A dotted border** can be crossed: an army can go through it to attack or
  move to the neighboring territory, one territory at most per season,
  whatever the terrain.
- **A border decorated with icons** (a chain of peaks, a jagged ridge, dense
  reeds) is **impassable**: the two territories touch, but no army goes from
  one to the other. The icon depends on the terrain on both sides.
- **Two territories that only touch at a corner** are not neighbors: a lone
  icon marks that point.

---

## 2. Commanding: nobles and chains

### The order chain

Each action season (spring, summer, autumn), each free or hostage noble can
send orders to **one army** of their player, even a distant one. These orders
form a **chain**, or order sheet, written in advance: one line per order, in
the form `POSITION SYMBOL [targets]` (where the army is, what it does, toward
where).

![Two chains being written, an attack and a maneuver, and their arrows on the map](/rules/en/chain.webp)

*Two chains being written: an attack (`A` arrows) and a maneuver (`M` arrows), drawn on the map.*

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
> | Spring | `ROS A BOI`: the army attacks BOI, an empty territory, and settles there. | `ROS A BOI`: <span style="color:#b3261e">the attack fails</span> (defender too strong, tie), or the army is dislodged. It is not in BOI. |
> | Summer | `BOI A ATL`: it attacks ATL and enters it. | <span style="color:#b3261e">`BOI A ATL`: invalid, the army is not in BOI. The chain is dropped.</span> |
> | Autumn | `P ATL`: it pillages ATL. | *No order: the army stays put.* |

**Loops.** A line in parentheses, `(…)`, is retried every season instead of
breaking the chain, until the loop ends; the chain then moves on to the next
order. How it ends depends on the order (last column of the table below).

```orders
(ROS A BOI)   # retries BOI every season until it succeeds
BOI A ATL     # then attacks ATL
```

If the attack fails in spring and again in summer, it is retried; it succeeds
in autumn, and `BOI A ATL` is played the following spring.

### The orders

| Order | Syntax | Effect | Loop `(…)` ends |
|---|---|---|---|
| Attack | `XXX A YYY` | Enters adjacent `YYY`, fighting if needed. An army that attacks receives no defensive support. | At the first success. |
| Defensive support | `XXX S YYY` | Strengthens the army that stays on `YYY`, provided it does not attack. Cancelled if `XXX` is attacked. | When the supported army leaves `YYY`, or there is no (longer) an army on `YYY`. |
| Offensive support | `XXX S YYY - ZZZ` | Strengthens the attack from `YYY` to `ZZZ`. `XXX` must be adjacent to `ZZZ`. Cancelled if `XXX` is attacked (unless from `ZZZ`). | When the supported attack succeeds, or there is no longer an army on `YYY`. |
| Maneuver | `XXX M DEST1 DEST2 …` | Splits the army among destinations without fighting ([details in appendix C](#rules-maneuver)). | When all its groups are delivered. |
| Pillage | `P XXX` | Degrades the territory's infrastructure and yields {{pillage_bonus}} R. With no infrastructure to pillage, the order is invalid. | At the first successful pillage. |
| Transfer | `XXX T YYY N` | Sends `N` R taken from the stock of the army's territory, through the [supply network](#rules-supply-network). | When the stock is no longer enough (it then sends what is left). |

What to remember:

- **An attack** targets a neighboring territory across a passable border. An
  army that attacks receives no defensive support, even if its attack fails.
- **A support** strengthens an army of any player. It is cancelled if the
  supporting army is attacked (even if the attack fails), dislodged or
  starving. The details of looping supports are in appendix C.
- **A maneuver** splits an army into groups, without fighting.
  - Each destination is written `TER/N` (N troops), `TER+` (all remaining
    troops) or a bare `TER` (one troop). Unassigned troops stay behind.
  - Groups leave at the end of the turn. An attack on the starting territory
    does not cancel the maneuver: the remaining troops defend the territory.
  - A group stays on its starting territory if its destination is held by the
    enemy or contested. A dislodged army retreats whole and does not
    maneuver.
  - The chain follows the group of the last listed destination. Examples and
    details in [appendix C](#rules-maneuver).
- **A transfer** sends resources from the stock of the army's territory to a
  castle, a village or an army, as long as a path exists in the [supply
  network](#rules-supply-network). An enemy army on the way blocks it. An army
  that transfers does nothing else that turn.

The details (maneuvers, nobles, transfer caps, edge cases) are in
[appendix C](#rules-edge-cases).

---

## 3. Combat

### What triggers a combat

A territory never holds more than one army. An army that **attacks** a
neighboring territory held by another army triggers a combat; toward an empty
territory, it simply advances.

The armies on territories neighboring the attacked one can **support** either
side: the attacker (offensive support) or the defender (defensive support).
Their strength adds to that of the army they support.

![An attack with support against a defense with support, drawn on the map by two houses](/rules/en/combat.webp)

> **Example.** Red orders `GRA A FRM`: the 2-troop army of Grandval attacks
> Fromentval, held by 2 blue troops. Red supports it with the 2-troop army of
> Ravincourt (`RVT S GRA - FRM`); blue supports the defense with the 2-troop
> army of Prérond (`PRT S FRM`). A noble accompanies each of the armies of
> Grandval, Ravincourt and Prérond; Fromentval has none. Each support is worth
> 2 troops + 1 for the noble = `+3`.

### Who wins

The **strength** of an army, attacking or defending, is the sum of:

- its size in troops;
- **+{{noble_command_bonus}}** if one of your free nobles accompanies it;
- the size of each army supporting it (noble bonus included);
- in defense only, **+{{castle_defense_bonus}}** with an active castle or
  fortified village, **+{{city_defense_bonus}}** with a city (the castle of a
  fief capital).

The strongest wins if it is alone at the top. In a tie, **the defense has the
edge**: the attacking army stays where it is. The beaten army is
**dislodged**: it retreats (see below) and the attacker enters its territory.

> **Example (the attack wins).** At Grandval, the attack weighs 2 troops
> + 1 for the noble + 3 of support = **6**. At Fromentval, the defense weighs
> 2 troops + 3 of support = **5**. The attack wins: the army of Fromentval is
> dislodged and the army of Grandval enters.

> **Example (tie).** If the noble of Ravincourt is absent, its support is only
> worth `+2` and the attack weighs 5, like the defense: the defense has the
> edge and the army of Grandval stays where it is.

![Two tied attacks on Fromentval, drawn on the map](/rules/en/combat-tie.webp)

> **Example (two tied attacks).** Fromentval is empty. Red orders `GRA A FRM` (1 troop from
> Grandval) with the support `RVT S GRA - FRM` (1 troop from Ravincourt): the
> attack weighs 1 + 1 = **2**. Blue orders `PRT A FRM` (2 troops from
> Prérond): **2** as well. No noble is present. A tie: nobody enters
> Fromentval, the armies stay where they are.

- Several attacks tied on the same territory: none of them gets in.
- Two armies attacking each other: the stronger dislodges the other.
- Attacks in a circle (A→B, B→C, C→A) all succeed if nothing stands in the
  way.
- Attacking your own army is a combat like any other. Two of your armies
  attacking each other both fail.
- Entering a territory changes who controls it: see [Control and
  occupation](#rules-control).

### Retreating

An army that is **dislodged**, driven off its territory by a winning attack,
falls back whole to a neighboring territory. An attack that fails does not
move. Order of preference:

1. an empty territory **anchored** to you (a member of one of your fiefs, or
   your capital), even if it is attacked this turn;
2. another empty territory, with no active castle, not attacked this turn;
3. one of your neighboring armies, which absorbs it: it gains `N − 1` troops (1
   if the beaten army has only one), so one troop is lost in the merge
   (non-famished armies first, then the smallest).

With nowhere to go, the army is **destroyed** (the fate of its nobles is
described below). Tie-breaks are in appendix C.

> **Note.** All the combats of a turn are resolved at the same time, retreats
> included. Two dislodged armies whose only way out is the same empty territory
> are therefore both destroyed if they belong to different players.

### Nobles and armies

A noble always accompanies an army, which acts as their escort and which they
follow in all its moves. As long as a free noble accompanies it, the army
gets **+{{noble_command_bonus}}** strength, once: several nobles on the same
army do not stack the bonus. Nobles count neither in losses nor in supply.

When an army is **destroyed**, its nobles are captured and become hostages of
the army of another player holding the territory; otherwise, they die.

A noble can send orders to any army of their player (section 2), but only the
one who accompanies it gives the bonus.

---

## 4. Feeding your armies

### The cost of an army

Supply is computed **at the end of every action season**, never in winter.
An army of `N` troops needs `{{cost_base}}^(N − 1)` rations:

| Size | 1 | 2 | 3 | 4 | 5 |
|---|---:|---:|---:|---:|---:|
| Rations | {{army_cost.1}} | {{army_cost.2}} | {{army_cost.3}} | {{army_cost.4}} | {{army_cost.5}} |

### Where the food comes from

1. **The territory's terrain** feeds the army standing on it: plain
   {{ration_terrain.plain}}, forest {{ration_terrain.forest}}, hill
   {{ration_terrain.hill}}, mountain {{ration_terrain.mountain}}, swamp
   {{ration_terrain.swamp}}.
2. **The rest comes from your sources**: your castles, your villages, your
   caches (a territory that keeps a stock) and your isolated mills. They feed
   armies within **{{supply_range}} territories**. Each of your supply depots
   on the way adds {{depot_range_bonus}} territories. Only an enemy army
   stops the flow.

<a id="rules-supply-network"></a>

**The supply network** is the set of territories the food flow reaches from a
source: up to {{supply_range}} territories, plus {{depot_range_bonus}} per
supply depot on the way, never crossing an enemy army. It is also used by
transfers: the `T` order ships R from the stock of the army's territory to a
castle, a village or an army, as long as a path exists in the network.

![A territory card: resources, army, nobles present](/rules/en/territory.webp)

Select an army or a source to see its supply line or zone. The treasury
summary shows the projected famine risk.

### Income and production

- **Territory income.** Each controlled territory yields
  {{territory_income}} R per action season, plus {{village_income}} R per
  village level. This income goes to its fief's capital, otherwise to your
  capital. It is never intercepted.
- **Mill.** A level `N` mill produces `N` R per action season. It pours its
  output into your neighboring castle, otherwise your neighboring village,
  otherwise keeps it on its own territory.
- **Village.** A village has a level from 0 (ruin) to
  {{village_max_level}}. While neutral, it fills its own stock, which you
  collect by taking it.

### Famine

An army short of rations is **famished** until the next supply. Its
**supplied value** `s` is the largest size it could have fed. A famished
army:

- defends at strength `s − 1`, without noble bonus;
- **cannot attack, support or transfer** (it can receive a transfer);
- can be targeted by a Revolt card (section 8).

If it is still hungry at the next supply, it first pillages the
infrastructure on its territory. If that is not enough, it **loses troops**
until it is back down to `s`. At `s = 0`, it disappears and its nobles die
with it.

> **Good to know.** You always have one full season to react: move the army
> closer to a source, split it, or send it food. The groups a maneuver
> creates stay famished until the next supply, but each one, being smaller,
> is easier to feed.

### Infrastructure and pillage

A territory carries a single infrastructure. A castle, a fortified village
and a supply depot only work while **active**: members of a fief, a player's
capital, or held by an army. Otherwise they are **inert**.

| Infrastructure | Role | If pillaged |
|---|---|---|
| Castle | Defense +{{castle_defense_bonus}}, source, receives income | Falls into ruin |
| Village | Source, income +{{village_income}} R per level | Loses 1 level (0 = ruin) |
| Fortified village | Like a village, plus a castle's defense | Its wall falls |
| Mill | `N` R per season | Loses 1 level, disappears at level 1 |
| Supply depot | Range +{{depot_range_bonus}} | Disappears |

A ruin cannot be pillaged and produces nothing. The stock of a pillaged
infrastructure is added to the pillager's loot.

---

<a id="rules-winter"></a>

## 5. Winter: build and invest

![The winter orders panel](/rules/en/winter.webp)

In winter, you fill in a sheet of direct orders, without chains. The main
investments:

| To… | Order | Cost |
|---|---|---|
| Recruit a troop | `R T XXX` | {{costs.troop}} R |
| Build or upgrade a mill | `C M XXX` | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} R |
| Build a castle, or fortify a village | `C C XXX` | {{costs.castle}} R |
| Build a supply depot | `C D XXX` | {{costs.supply_depot}} R |
| Found a fief | `T F NNN XXX YYY ZZZ…` | {{costs.fief_per_territory}} R per territory |
| Split a fief | `T F NNN XXX YYY ZZZ…` on territories of one of your fiefs | {{costs.split_per_territory}} R per detached territory |
| Annex a territory to a fief | `T X NNN XXX YYY` | {{costs.annex_per_territory}} R |
| Raise a fief by one rank | `T R NNN XXX` | {{costs.rank_per_territory}} R per territory |
| Renounce a claim | `T C HHH` | free |
| Renounce an exiled or usurped title | `T D NNN XXX` | free |
| Designate your capital | `E C XXX` | free |
| Send R to another player | `G XXX YYY N` | free |

The full list is in appendix B. What you need to know:

- **You pay on the spot, then from the nearest.** The cost is taken from the
  stock of the target territory, then from your nearest sources. If the total
  falls short, the order is refused and nothing is taken.
- **You only build at home.** The territory must be controlled by you, and
  not occupied by the enemy.
- **Gifts go first.** All `G` orders are paid before the other management
  orders, and the R given only arrive once every `G` has been paid: a gift
  funds its recipient's spending, but cannot be given on the same winter.
- **Stocks melt in winter.** Each castle, village and mill keeps only its
  stock divided by {{winter_stock_divisor}}, rounded up (5 R becomes 3 R).
  Depots keep everything. What remains is then brought back to your capital,
  leaving at most {{village_stock_cap}} R in each village and
  {{castle_stock_cap}} R in each castle.
- **Prosperity is born from losses.** Every {{prosperity_loss_threshold}} R
  lost over the winter, across the whole map, founds or grows a village near
  where the stock was lost.

Winter orders resolve in steps, in a fixed order: the pope's sanctions,
royal orders, management, inquiries and filed trials, dissolutions,
marriages, elections, investiture, end of winter, then judgments and
assassinations. The details are in appendix B.

---

## 6. Nobles, fiefs and the crown

<a id="rules-noble-deck"></a>

### The noble deck

Nobles are drawn from a **deck shared** by all players, which mixes noble
cards (a first name, a sex) and dignity cards.

- **Draw**: `T N`, once per winter.
- **Recruit**: `R N CCC XXX` brings the noble of card `CCC` onto `XXX`, which
  must be a castle or village of yours, with one of your armies. The noble
  can give orders from the next season on. He arrives with the army: if that
  army is ordered to move (a maneuver included) the same season, the noble
  follows it, according to his noble markers if he has any, otherwise to the
  last territory of the maneuver.
- **Cap**: you own at most {{noble_limit}} living nobles. Each bastard raises
  this cap by 1, up to {{noble_limit_max}}.
- **Hand**: {{special_orders.hand_limit}} cards at most, all decks combined.
  `D C CCC` discards a card.

Noble cards (`R N`), claim cards (`C N`) and dignity cards (`D N`) can be
played in any season: in spring, summer and autumn you write them in the
special orders box; in winter, on the winter sheet. They take effect at the
start of the turn, before any movement.

### Hostages and prisoners

A captured noble becomes a **hostage** of the army that took them. A bastard
goes straight to the **dungeon**. In winter, the captor can switch a
prisoner between hostage and dungeon (`O N` / `P N`), hand them over or
return them (`H N`).

- A **hostage** can still issue a chain for their player, but their captor
  reads it.
- In the **dungeon**, they command nothing, and their dignities and religious
  titles are suspended.

### Fiefs

A **fief** is founded in winter with `T F`: at least 3 controlled,
contiguous territories, the first of which, the **capital**, carries a
castle. Its title follows its size: **barony** (3), **county** (4),
**marquisate** (5), **duchy** (6 or more). The capital's castle becomes a
**city**.

- A fief is worth **1 influence point**, whatever its rank.
- Its members stay yours even when occupied. Only conquering its capital
  brings it down (section 3).
- You expand it with `T X` and raise it one rank with `T R`, once per
  winter.
- You can **split** it with `T F NNN XXX YYY ZZZ…`: the detached group (3 or
  more connected territories, never the fief's capital) forms a new fief whose
  capital `XXX`, a castle, becomes a city, for {{costs.split_per_territory}} R
  per detached territory. The new fief must rank strictly below the original
  one (a county yields a fief of 3 territories, a marquisate 3 or 4, a duchy 3
  to 5), and the original fief keeps at least 3 connected territories. The
  original fief's title does not change.
- If its holder dies, the fief becomes **vacant** and stays with your player.
  It still produces and still counts. Name a new holder with `T A`, otherwise
  the first noble of your line receives it at the end of winter. A vacant fief
  that is conquered passes to the conqueror, still vacant.

**Conquering a fief.** Only an army carrying a **free noble** (neither hostage
nor prisoner) takes a fief's capital; without a noble, it occupies it. The whole
fief passes to its player: the noble becomes the **usurper** and the previous
holder the **exile**, whose title has no effect. Retaking the capital with an
army, with or without a noble, restores the exile. `T D NNN XXX` renounces an
exiled or usurped title for free. Details in the FAQ.

**The line of succession** is the order in which you recruited your nobles,
bastards always last. A noble only receives a title if the nobles **of the
same sex** ahead of them already hold a title at least as high. Clergy block
no one.

<a id="rules-control"></a>

### Control and occupation

- **Outside a fief**, a territory is yours as long as one of your armies
  stands on it; it turns neutral again as soon as it leaves.
- **A fief is solid.** Its members stay yours even when occupied by the
  enemy. Only conquering the **fief's capital** brings it down, and that
  takes an army accompanied by a free noble (see "Fiefs" above). Without a noble,
  the army occupies the capital without taking it.
- **A territory occupied by the enemy** serves neither as a source nor as a
  depot, and accepts no winter investment. Its income still comes to you.
- **Your capital** stays yours, even when empty.

### Marriages and alliances

![The lineage and alliances tree](/rules/en/lineage.webp)

Two free, unmarried nobles of different sexes and of two different players
marry in winter if **each player** writes the order: `M N NNN MMM` on one
side, `M N MMM NNN` on the other. Without the matching order, the marriage
is refused.

A bishop, a cardinal or the pope cannot marry while holding the title.
Marriages are concluded before elections: a man who is both betrothed
(matching orders) and a candidate is married first, his candidacy is rejected
and the votes backing him are lost.

Each marriage has a **weight**: that of the weaker spouse, based on their
rank in the line and their title, plus 1 for each other marriage between the
same two houses.

- **The head marriage** is the heaviest marriage for both houses. It forms a
  **full alliance**: the two scores add up toward a **shared victory**, but
  neither house can win alone.
- **The other marriages** are **influence marriages**: each house gains as
  many points as the titles held by the other house's spouse: 1 per fief
  they hold, plus 1 if they are king.
- A bastard's marriage is not an alliance.

The **Lineage and alliances** view shows the families, marriages and claims,
and offers a victory simulator.

<a id="rules-claims"></a>

### Claims

One of your nobles recruited during a marriage between one of yours and
another player's noble `CCC` can claim `CCC`'s titles: `C N HHH CCC`, with a
claim card (`CLM`). When `CCC` dies, their fiefs pass to the first living
heir, from the oldest Claim to the most recent. A Claim is public.

- If, when `CCC` dies, the fief's capital carries an army with a free noble
  (the former owner's garrison included), that noble usurps the fief and the
  heir receives the **exiled** title; otherwise the heir becomes the holder.
- `T C HHH` renounces a Claim for free: the card returns to the discard pile.
  Details in the FAQ.

<a id="rules-dignities"></a>

### Dignities

A dignity card is played with `D N NNN CCC` on any noble, yours or someone
else's. A dignity is worth no influence point: its value lies in its effects.

- **The bastard** (`BAS`) is played on any noble. It raises your noble cap,
  closes the line of succession, cannot be king, and its marriage is not an
  alliance.
- **Ladies' dignities** are only played on a lady, who carries at most one
  visible and one hidden. A **blocked** dignity forbids marriage; a **free**
  dignity allows it.

| Dignity | Code | Marriage | Effect |
|---|---|---|---|
| D'Arc | `ARC` | Blocked | +1 strength to the army she commands. |
| Castellan | `CTL` | Free | In a castle, reveals the orders issued on her fief. |
| Abbess | `ABB` | Blocked | Tied to a region: reveals the chains issued there. |
| Herbalist | `HRB` | Blocked | Shields her territory and its neighbors from plague; her army eats 2 rations less. |
| Astrologer | `AST` | Free | Shows the next 3 calamities; `V C NNN I` strikes one off per winter. |
| Chevalier d'Éon | `EON` | Free (unmarried) | Hidden: the lady presents as a man. |
| Correspondent | `COR` | Free | Hidden: as a player's hostage, reveals all their orders. |
| Spy | `ESP` | Free | Hidden: as a player's hostage, reveals their whole hand. |
| Poisoner | `EMP` | Free | Hidden: enemy armies in her region eat 1 ration more. |
| Witch | `SOR` | Free | Hidden: `S R` steers a calamity toward her region. |

Hidden dignities are known only to their player, until an inquiry, a capture
or a trial reveals them. The finer rules of each dignity are in appendix C.

### The crown

**The king** is a man, not a bastard, who cannot be pope. The crown is worth
**1 influence point**, on top of his fiefs. The king reigns for life and
keeps his powers as a hostage. If he is in the dungeon, the **queen** rules
as regent in his place.

- **Royal orders** (`W X`, `W R`, `W F`, `W G`): authorize annexing a
  territory of another fief, make a rank raise or a fief foundation free,
  grant a crown fief. Each type can be used at most
  {{royal.orders_per_winter}} time(s) per winter.
- **Royal rent**: 1 R per fief on the map each action season; the queen
  receives half.
- **Royal tax**: the Tax card played by the king on a fief that is not his
  (section 8).

**Electing a king.** If the throne is vacant, at least 3 titled nobles can
vote and the clergy can anoint, an election opens. Put forward a candidate
with `K R NNN` (a man, free or hostage, holding a fief, not excommunicated, neither bishop, cardinal nor pope), then vote with
`V R NNN`. Each titled noble gives one vote to their player. The winner must
be alone at the top, with **at least 3 votes**, including the
**anointing**: two bishops' votes, or one vote from a cardinal or the pope.

**When the king dies**, his first eligible Claim heir receives the crown.
Otherwise the queen rules as regent and the throne is vacant.

---

## 7. The Church

![The Realm bookmark: pope, cardinals and bishops](/rules/en/realm.webp)

The map is divided into **bishoprics**, the same regions as the calamities.
The **papacy** is worth **1 influence point**; bishops and cardinals score no
points, but they bring votes and powers.

### Bishops

A bishopric without a bishop opens an election in winter as soon as **each
of its villages and castles** is held by a player.

- **Candidacy**: `K E NNN BBB`, where `BBB` is the bishopric's seed village.
  The candidate is an unmarried, non-excommunicated man, free or hostage (not in a dungeon).
- **Vote**: `V E NNN BBB`. Your player weighs 1 vote per village or castle held in
  the bishopric (2 for the seed village), plus 1 per bishop, 2 per cardinal,
  3 for the pope and 1 per abbess of that bishopric.
- The best-placed candidate wins, if alone at the top. Otherwise the seat
  stays vacant until the next winter.

### Cardinals and the pope

A **cardinal** is a promoted bishop, in one of two ways: through the `CAR`
card (`D N NNN CAR`), effective at once, or through the purchase
`N C NNN` for {{religion.cardinal_cost}} R, effective at the end of winter.
The number of cardinals is capped according to the number of players.

As soon as 2 cardinals are in play and the papal throne is empty, a
**conclave** opens. Candidates are bishops or cardinals (`K P NNN`). Only
cardinals vote, one vote each (`V P NNN`). The winner needs **more than half**
of all cardinals.

A title won in winter only serves from the next winter on. A religious title
is lost on death or through excommunication, never through capture.

### The Church's powers

| Power | Who | Order | Effect |
|---|---|---|---|
| Excommunicate / lift | Pope | `X E NNN` / `X L NNN` | Strips the noble of votes and candidacy; a bishop or cardinal loses the title. One per winter, one excommunicated noble at a time per player. |
| Inquiry | Cardinal or pope | `Q HHH NNN` | Reveals `NNN`'s hidden dignity to everyone, and to you alone the commissioner of an assassination. Costs 1 to 5 R depending on the target's rank. |
| Trial | Two cardinals | `J HHH NNN` each | Executes an unmarried lady who carries a dignity (except the Abbess), an excommunicated noble, or an assassination commissioner. The king escapes it. |
| Dissolve a marriage | Pope, at a spouse's request | `X D NNN` from both sides | The spouses are single again. |
| Tithe | Bishop, cardinal or pope | `P DI HHH XXX` | Tax card: diverts a bishopric's mill output (section 8). |
| Appease a revolt | Cleric or abbess | `P FQ HHH TER` / `P PQ HHH TER` | Removes a rebel army (section 8). |

---

## 8. Special cards and calamities

Cards are played in spring, summer or autumn, in the **special cards**
field, without a noble. They resolve before army orders. In winter, your hand
refills by itself, up to {{special_orders.draw_orders_limit}} cards per
winter across all decks.

The deck grows with the table: it holds
{{special_orders.bonus_cards_base}} + {{special_orders.bonus_cards_per_player}} × players
bonus cards and {{special_orders.calamity_cards_base}} +
{{special_orders.calamity_cards_per_player}} × players calamities.

| Players | Bonus cards | Calamities | Deck | Calamities per season (max) |
|---|---|---|---|---|
{{special_orders.deck_rows}}

Bonus cards held in hand are out of the draw pile: the deck is sized so that
bonus cards always remain to draw. The number of calamities that can be
scheduled per season rises by one every
{{special_orders.slot_players_per_extra}} players. Every type of card appears at
least once in the deck, even at a small table.

<a id="rules-calamities"></a>

### Calamities

| | Calamity | Effect on its region |
|---|---|---|
| <img src="/icons/reaper-scythe.svg" width="22" alt=""> | Plague | Divides armies by {{special_orders.effects.plague_army_divisor}} and can kill nobles. |
| <img src="/icons/raining.svg" width="22" alt=""> | Bad weather | Blocks moves leaving or entering the region (except armies that stay put and defensive supports); mills produce nothing. |
| <img src="/icons/desert-skull.svg" width="22" alt=""> | Bad harvest | Removes terrain rations and territory income. |

A drawn calamity is scheduled for the following year, within the slots of
each season (see the table above). It is announced as soon as it is drawn, and the **spring omen**
reveals the season and region of every calamity of the year.

<a id="rules-bonus-cards"></a>

### Bonus cards

| | Card | Order | Effect |
|---|---|---|---|
| <img src="/icons/sun.svg" width="22" alt=""> | Fair weather | `P FW XXX` | Cancels bad weather; otherwise doubles the region's mill output. |
| <img src="/icons/wheat.svg" width="22" alt=""> | Abundant harvest | `P AH XXX` | Cancels a bad harvest; otherwise doubles the region's rations and income. |
| <img src="/icons/uprising.svg" width="22" alt=""> | Revolt | `P RV TER` | Raises rebels, or turns a famished army (see below). |
| | Tax | `P TX …` / `P DI …` | Seigneurial tax, royal tax or tithe. |
| | Tunnel | `P SO …` | Frees a noble, or lets an attack ignore walls. |
| | Ambush | `P EM AAA BBB` | If the attack wins, captures a noble of the beaten army. |
| | Assassination | `P AS HHH NNN` | Kills `NNN`, in secret. Also playable in winter. |
| | Justice | `P JU HHH` | Executes `HHH` if they commissioned an assassination. Also playable in winter. |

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

- **Seigneurial tax** (`P TX XXX`, or `P TX HHH XXX` by the holder): doubles
  the territory income of one of your fiefs for the season.
- **Royal tax** (`P TX KKK XXX`, by the king): creates for you the same amount
  as the income of a fief that is not yours.
- **Tithe** (`P DI HHH XXX`, or `P DI HHH` for the pope over every
  bishopric): diverts the bishopric's mill output to your capital. A bishop
  can only tithe their own bishopric; a cardinal can tithe any bishopric,
  even another player's, whatever the lord of the fief that contains it
  says. However, if the bishopric's own bishop levies the tithe, they come
  before the cardinals. A tithe is always written `DI`, never `TX`.

Any tax makes the fief or bishopric eligible for Revolt for two seasons.

**Appeasement.** A cleric removes a rebel army, without a card, once per
season:

- `P FQ HHH TER`, the free rite, in their region: a d6 succeeds on 1 to 3,
  fails on 4 or 5, and kills the cleric on 6;
- `P PQ HHH TER`, the paid, risk-free appeasement:
  {{religion.appeasement_cost_base}}^size R.

**Assassination and Justice.** An assassination is unsigned: only the
commissioner and those who investigate the victim or the commissioner know
the culprit. Justice only strikes the guilty: played on an innocent, it is
lost.

**Rumors.** The report hints, without naming anyone, at the cards going
around in players' hands.

---

## 9. End of game and victory

![The scores panel and each player's goal](/rules/en/scores.webp)

**Influence.** Your influence score is the sum of:

- your **titles**: 1 point per fief (vacant ones included), 1 for the crown
  and 1 for the papacy;
- your **influence marriages**: the titles held by the spouse of each house allied to
  you by a secondary marriage;
- your **head ally's** influence, if you have one.

Dignities, bishoprics, cardinalates, territories, armies and resources score
nothing.

**Goal.** It depends on the number of players, and is shown in the scores
panel.

| Players | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---:|---:|---:|---:|---:|---:|---:|
| Alone | 3 | 5 | 6 | 8 | 9 | 11 | 12 |
| In a head alliance | — | 6 | 8 | 9 | 11 | 13 | 15 |

**End of game.** The game stops after the turn in which:

- a player without a head alliance reaches the solo goal;
- or an allied couple together reaches the alliance goal;
- or only one player is left;
- or the last year has been played. The best score then wins.

**Victory.** The winner, or the winning couple, earns a **major victory**.
Among the houses linked to the winner by marriages, the one with the
strongest link earns a **minor victory**, unless there is a tie. The others
fail. Ties are broken by solo victory first, then score, the crown and the
number of territories. Players still tied win together. A game where nobody
holds a title has no winner.

**Elimination.** A player with no fief, no capital and no army left is
eliminated. Nobles alone do not keep a player in the game.

---

## 10. Messages between houses

The game chat lets houses write to one another without going through orders.
It exists in online games only: it is absent in hotseat.

- **Channels.** The **public room** gathers every house. A **private
  conversation** links two houses, and each pair of houses has just one;
  there are no groups. You can open a new conversation with any house still
  in play, and keep the existing ones even if the other house is eliminated.
  An eliminated player can still write.
- **Signature.** Each message is signed with the name of your house, with its
  crest and colour. Your account never appears.
- **Who reads what.** Everyone reads the public room. A private conversation
  is read only by its two houses. The **host who plays no house**, the
  observer, reads the room and every private conversation, without writing in
  them: if you play in a game, know that what you write in private can be read
  by that host. A host who plays a house reads like everyone else.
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

## 11. Lobby, map vote and house names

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
- **The houses.** When the game starts, the map is generated from the chosen
  seed and each house receives its starting territory.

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
| `XXX A YYY` | Attack or move to an adjacent territory |
| `XXX S YYY` | Defensive support of the army on `YYY` |
| `XXX S YYY - ZZZ` | Offensive support of the attack `YYY` → `ZZZ` |
| `XXX M DEST1 DEST2 …` | Maneuver: `DEST` = `TER`, `TER/N` or `TER+`, then `*` or `*NNN` to send nobles there |
| `P XXX` | Pillage |
| `XXX T YYY N` | Transfer of `N` R |
| `( … )` | Loop line, retried until it succeeds |

**Noble cards** (any season)

| Syntax | Order |
|---|---|
| `R N CCC XXX` | Recruit the noble of card `CCC` on `XXX` |
| `C N HHH CCC` | `HHH` claims `CCC`'s titles (`CLM` card) |
| `D N NNN CCC` | Grant dignity `CCC` to `NNN` (`ABB` also takes a region) |

**Special cards** (spring, summer, autumn)

| Syntax | Card |
|---|---|
| `P FW XXX` · `P AH XXX` | Fair weather · Abundant harvest, on a region's seed village |
| `P RV TER` | Revolt |
| `P TX XXX` · `P TX HHH XXX` · `P TX KKK XXX` | Seigneurial tax · by the holder · royal tax |
| `P DI HHH XXX` · `P DI HHH` | Tithe on a bishopric · the pope's tithe |
| `P FQ HHH TER` · `P PQ HHH TER` | Appeasement: free rite · paid |
| `P SO NNN` · `P SO AAA - BBB` | Tunnel: escape · attack under the walls |
| `P EM AAA BBB` | Ambush |
| `P AS HHH NNN` | Assassination (also in winter) |
| `P JU HHH` | Justice (also in winter) |

---

<a id="rules-winter-orders"></a>

## Appendix B — Winter orders

| Syntax | Order | Main condition | Cost |
|---|---|---|---|
| `T N` | Draw a noble card | once per winter, hand not full | 0 |
| `D C CCC` | Discard a card from your hand | — | 0 |
| `R N CCC XXX` | Recruit a noble | castle or village of yours, with one of your armies | 0 |
| `C N HHH CCC` | Claim | `CLM` card; `HHH` recruited during a marriage with `CCC` | 0 |
| `D N NNN CCC` | Grant a dignity | card in hand | 0 |
| `R T XXX` | Recruit a troop | one of your free nobles on `XXX` or next to it | {{costs.troop}} |
| `C M XXX` | Mill: build or upgrade | new: empty territory next to a castle or village; level 3 at most | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} |
| `C C XXX` | Castle, or fortify a village | — | {{costs.castle}} |
| `C D XXX` | Supply depot | — | {{costs.supply_depot}} |
| `E C XXX` | Designate your capital | one of your castles | 0 |
| `G XXX YYY N` | Send R to another player | from your castle or village to theirs | 0 |
| `O N NNN` · `P N NNN` | Prisoner as hostage · in the dungeon | a prisoner you hold | 0 |
| `H N NNN XXX [O\|P]` | Hand a noble to another player's army | your noble, or a prisoner you hold | 0 |
| `T F NNN XXX YYY ZZZ…` | Found a fief | 3 or more contiguous territories of yours, capital with a castle | {{costs.fief_per_territory}} / territory |
| `T A NNN XXX` | Assign a vacant fief | — | 0 |
| `T X NNN XXX YYY` | Annex `YYY` to fief `XXX` | `YYY` adjacent, held by your army; the king's consent if it belongs to another fief | {{costs.annex_per_territory}} |
| `T R NNN XXX` | Raise the fief one rank | once per winter, no higher than duchy | {{costs.rank_per_territory}} / territory |
| `T C HHH` | Renounce heir `HHH`'s Claim | `HHH` holds a Claim of yours | 0 |
| `T D NNN XXX` | Renounce `NNN`'s exiled or usurped title on fief `XXX` | `NNN` holds that title | 0 |
| `M N NNN MMM` | Marriage | matching order from the other player | 0 |
| `W X` · `W R` · `W F` · `W G` | Royal orders | king or regent | 0 |
| `K R NNN` · `V R NNN` | Candidacy and vote for the throne | vacant throne | 0 |
| `K E NNN BBB` · `V E NNN BBB` | Candidacy and vote for a bishopric | vacant bishopric | 0 |
| `K P NNN` · `V P NNN` | Candidacy and vote in the conclave | at least 2 cardinals | 0 |
| `N C NNN` | Promote your bishop to cardinal | — | {{religion.cardinal_cost}} |
| `X E NNN` · `X L NNN` | Excommunicate · lift the excommunication | pope | 0 |
| `X D NNN` | Dissolve a marriage | pope and a spouse's request | 0 |
| `Q HHH NNN` | Inquiry | cardinal or pope, one per winter | 1 to 5 |
| `J HHH NNN` | Trial | two cardinals on the same target | 0 |
| `V C NNN I` | Strike off an announced calamity | Astrologer | 0 |
| `S R NNN CAL` · `S R NNN N` | Witch's ritual | a single ritual per winter, all players combined | 0 |

**Resolution order.** Each step sees the outcome of the previous ones:

1. the state is frozen: a seat freed this winter is only elected next
   winter;
2. excommunications and lifts;
3. royal orders, then management (investments, cardinal purchases, noble
   cards);
4. inquiries and filing of trials;
5. marriage dissolutions;
6. marriages;
7. elections: bishoprics, conclave, then the throne;
8. investiture of the elected;
9. end of winter: hands, vacant fiefs, stock conservation and
   repatriation, prosperity;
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
  until the turn is resolved: the resolution does not read them until you seal
  them again.
- Only you read the content of your sketch; the other players see only the
  state of your house.
- When the turn is resolved, unsealed sketches are discarded. If the host
  triggers the resolution before everyone has sealed, they seal your sketch for
  you if it is valid; an invalid sketch is discarded and your house plays with
  no orders this turn.

### Chains and orders

- **Offensive support of one of your armies.** If it opens the chain, your
  supported army must have the announced attack as its current order.
- **Supporting another player's army.** It is only recalled by a note, unless
  you can read its chain because one of its nobles is your hostage: the
  support is then judged as for your own armies.
- **Cut support.** An attack cuts a support as soon as it targets the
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
  it, including an army supporting, pillaging or with No Orders. An
  army that attacks gives it up, even if its attack fails.
- **Self-capture.** An army can attack your own empty castle to move in,
  without the castle's defense pushing it back.
- **Transfer.** The recipient is a castle, a village, or another player's
  army that controls its own territory. The amount is capped at
  `{{cost_base}}^(N − 1)` for an army of `N` troops. As a loop, a short stock
  sends what is left and ends the order.
- **Bad weather.** A move blocked by bad weather does not break the chain:
  the line waits for the next season.

<a id="rules-maneuver"></a>

### Maneuvers

`XXX M DEST [DEST …]`, where `DEST` is written `TER`,
`TER/N` or `TER+`, optionally followed by `*NNN` (one noble) or `*` (all
remaining nobles). `TER` is adjacent to `XXX` or equal to `XXX`. A bare `TER`
means `TER/1`, `TER/N` sends `N` troops (`N ≥ 1`), `TER+` sends all the
troops not assigned to the other destinations. Only one `+` is allowed, on
the last destination. Unassigned troops stay behind when there is no `+`; a
repeated destination adds up its troops (`YYY/2 YYY` = `YYY/3`). Examples:

| Order | Effect |
|---|---|
| `BRI M ATL+` | The whole army leaves for ATL. |
| `BRI M ATL/2` | Two troops leave for ATL, the rest stays. |
| `BRI M ATL/2 BRI+` | Same, and the chain stays with the rest. |
| `BRI M ATL/2*HUG NOR+` | HUG leaves with the two troops sent to ATL; the rest, with the chain, goes to NOR. |

- *Strength during the turn.* The order is planned at the start of the turn:
  the troops that stay make up the army's strength for the whole turn
  (defense, defensive supports received, the `+1` command bonus only if a
  noble stays). Departing troops have no effect on combat. An army that
  leaves entirely has no troops of its own to defend with, but the defensive
  supports it receives still apply, so supporters can cover the territory
  while the army redeploys; without support only a castle's fixed bonus
  defends it, and keeping one troop (`BRI M BRI/1 ATL+`) also gives it a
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
- *On the map.* Each group is an arrow marked `M`. Two badges say what
  travels with it:
  <img src="/icons/intent-nobles.svg" width="22" alt="pawn"> the nobles that go with this group (their code is written beside it, `*` for "all the remaining ones") and
  <img src="/icons/intent-chain.svg" width="22" alt="sheet"> the chain's order sheet, which follows the group of the last listed destination.
  The nobles you do not name travel with that sheet, unless a `*` takes them all.

  ![XXX M YYY/2*HUG ZZZ+: 2 troops and HUG to YYY, the rest and the order sheet to ZZZ](/rules/maneuver-example.svg)

  Here `XXX M YYY/2*HUG ZZZ+` sends 2 troops and HUG to YYY; the other 4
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
  is delivered and `ZZZ+` is not, next season the order becomes `XXX M ZZZ+`.
- *Bad weather.* A starting army in a hit region makes the order invalid
  (the chain waits); groups whose destination is hit are dropped; if none
  is left, the order is invalid.

### Combat

- An attack on a territory held by your army is a combat like any other.
- A repelled attack still blocks its destination, unless it lost a
  head-to-head.
- A ruined castle gives no defense, even as a fief capital.

### Retreats

- On a tie within a category, the territory nearest to one of your castles or
  villages wins, then the lowest trigram.
- A host army must be yours and must not have been dislodged. It gains
  `N − 1` troops (or 1 if `N = 1`).
- The attacker's starting territory is always excluded. An anchored castle,
  of any player, blocks a retreat; an inert castle does not.
- Two armies with no other way out than the same empty territory are
  destroyed if they have different owners. Otherwise the first (origin
  territory with the lowest trigram) occupies the territory and the others
  merge into it with the friendly merge rule: `N − 1` troops (or 1 if
  `N = 1`).

### Supply

- Your sources' reserve serves the nearest armies first, then the smallest.
  An army the reserve cannot cover takes just enough to feed its value `s`,
  and leaves the rest to the next ones.
- Without a capital, each territory pays its income to the nearest castle,
  otherwise to the nearest village.
- A mill with no controller produces on its own territory. The army that
  takes it finds that stock.
- Upgrading a mill is paid first from its own stock, then from that of the
  infrastructure it feeds.
- At the end of winter, a mill's stock joins the infrastructure it feeds.
  Stocks outside castles, villages, mills and depots are lost.
- **Prosperity**: each foundation renovates a ruined village, otherwise
  founds a village on the nearest free territory, otherwise turns a depot
  into a village, otherwise raises a village one level.

### Ruins and capitals

- `C C` on a ruined castle rebuilds it. On any other ruin, any building
  replaces it.
- The ruined castle of a fief capital remains the capital: the fief holds,
  without defense, and only `C C` can be built there.
- A famished army that pillages its territory can bring a fief capital to
  ruin.

### Nobles, titles and dignities

- **Bastard**: they only receive a new fief if they are the last of your
  line. A bastard card played on an heir cancels their Claim.
- **Dignities**: their bonuses are suspended in the dungeon. A hostage lady
  keeps them, and her captor also benefits from the passive bonuses.
- **Chevalier d'Éon**: once unmasked (by capture, inquiry, or a Claim
  targeting her marriage), she is excommunicated ex officio.
- **Witch**: `S R NNN CAL` calls a calamity (`PE`, `MT` or `FA`) onto her
  region if it is drawn; `S R NNN N` sets the season of the first calamity
  drawn (1, 2 or 3). Once unmasked, she is excommunicated.
- **Queen and regent**: the queen is the king's wife. She keeps her title as
  a widow, and loses it if she remarries. As regent, she issues the royal
  orders and the royal tax.
- **Crown fief**: a fief whose player has no noble left passes to the crown,
  if there is a king. Only `W G` grants it.
- **Marriage and elections**: a married noble cannot become bishop or pope.
  He can become king.
- **Inquiry on a dead noble**: it costs the price of the title they held at
  death.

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
- Ambush: the captured noble is the first in line of succession among those
  of the beaten army.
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

**The resolution.** The attack weighs 2 + 1 of support = 3, against 2 in
defense. The noble bonuses apply on both sides and change nothing. Hugues
enters ATL. Brune's army falls back to NOR, an empty territory that was not
attacked, and MIA follows it.

**The report.** Brune, who fought, sees the details: 3 against 2, with FOU's
support. An outside player only sees that ATL changed hands.

---

*Crown & Borough draws on [Fief](https://boardgamegeek.com/boardgame/107704/fief)
for its feudal setting and on [Diplomacy](https://boardgamegeek.com/boardgame/483/diplomacy)
for its simultaneous orders and supports.*
