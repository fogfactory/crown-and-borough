# Game Rules — Crown & Borough

Crown & Borough is a turn-based medieval strategy game played on a map of
territories. Everyone writes their orders in secret, then all of them are
resolved **at the same time**, season after season. The numbers quoted here
come from the server configuration; when in doubt, the engine is the
reference.

---

## Everything you need to win

![The map and the command post in spring](/rules/en/overview.webp)

- **You win with titles.** Each fief, the crown and the papacy is worth
  1 influence point. Territories, armies and gold score nothing by
  themselves: they are how you found and hold fiefs.
- **Reach the goal before the end.** The game stops as soon as a player, or
  an allied couple, reaches their influence goal. Otherwise the best score
  in the last year wins.
- **Your nobles give the orders.** Each noble writes a single order chain per
  season for one of your armies. The more nobles you have, the more you can
  do.
- **A big army is very expensive.** Its food cost doubles with every extra
  troop, and an army cut off from its supply goes famished.
- **Winter is for building.** There is no fighting in winter: you build,
  found fiefs, marry your nobles and elect bishops, popes and kings.
- **Marriage is a weapon.** A head marriage joins two houses for a shared
  victory; your other marriages bring you the influence of your spouse's titles.

---

## 1. A year in four seasons

A game lasts 1 to 50 years (10 by default). Each year has four turns:
**spring, summer, autumn** (the action seasons) and **winter**. The interface
shows the historical year `1000 + year`.

**The call to candidacies.** When, at the start of winter, an election
(bishopric, conclave or throne) is open and at least one noble can stand in it,
an extra turn is inserted between autumn and winter. It is a real turn: it has
its deadline and resolves by itself at the deadline. But it counts neither among
the turns, nor among the years or seasons of the game; it carries the season and
the year of the winter it precedes. Its sheet holds only candidacy lines `K E`,
`K P` and `K R`: no chain, no card, no other order. Candidacies are public to
everyone and binding: they cannot be withdrawn. The chat stays open to bargain
for votes. A house with no eligible noble need not seal, but it is told about the
turn (with its number of voices in the called elections if you turned
notifications on). See section 7 for the elections.

**Setup.** A game seats 2 to 12 players. Each player starts with:

- a **capital**: a castle on a non-mountain territory, with
  {{starting_resources}} R in stock and an army of {{starting_troops}}
  troops;
- {{starting_nobles}} free nobles;
- {{starting_outposts}} one-troop outposts on neighboring territories.

**An action season** goes like this:

1. you write one order chain per noble, and play your cards;
2. the engine resolves everyone together: supports, combats, moves, retreats
   and transfers;
3. territory control is updated;
4. supply is computed on these final positions: income, production, rations
   and famine;
5. everyone receives their turn report.

**Your house's orders** have three states, visible to every player, house by
house:

| State | Meaning |
|---|---|
| **Pending** | you have recorded and sealed nothing this turn |
| **Sketched** | a sketch is saved on the server; you find it again after a refresh or from another device |
| **Sealed** | your orders are sealed: only sealed orders are read by the resolution and count to say your house has played |

- **Save the sketch** keeps your orders as they are, even incomplete or
  invalid, without checking anything. Nothing is saved automatically.
- **Seal the orders** checks them: an error gets them refused whole (see
  below). You can seal again over orders that are already sealed.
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

**Winter** is a truce: no chains, no moves, no combat. You invest, and
manage your nobles and titles (section 5).

**What is public, what is secret.** The map, armies, stocks, infrastructure
and noble positions are visible to everyone. Your **intentions** stay
secret: online, only the participants in a chain or a combat see its
details. Everyone else sees only the outcome.

> Appendix D walks through a full turn on an example.

---

## 2. Commanding: nobles and chains

### The order chain

A **chain** is a sequence of orders written in advance for **a whole army**.
Each free or hostage noble issues **one per season**, for any army of their
player, even a distant one. The interface adds the noble's name at the top
for you: you only write the order lines, one per line, in the form
`POSITION SYMBOL [targets]`.

![Two chains being written, and their arrows on the map](/rules/en/chain.webp)

- **One line per season.** An army carries out a single line each action
  season: with `ROS A BOI` then `BOI A ATL`, it reaches BOI this season and
  ATL the next. The chain stays attached to the army until it ends.
- **single or loop.** A plain line breaks the chain if it fails. A line in
  parentheses, `(…)`, stays on its order until it is done, then the chain moves on to the next line. A failing order is retried; a pillage repeats while the territory still carries an infrastructure that can be pillaged.
- **A new chain replaces the old one.** If two of your nobles target the
  same army in the same season, neither chain is received.
- **Without a chain, the army has "No Orders".** It stays put and defends
  normally.
- **Errors are refused up front.** Faulty orders (syntax, territories
  that are not adjacent, and so on) cannot be sealed: they are rejected whole,
  with the line to fix. The interface flags these while you type.
- **Warnings block nothing.** The interface also flags an accepted order that
  will not run as written: a starving army that attacks, supports or
  transfers, a pillage with nothing to pillage, a transfer without a
  recipient, an invalid maneuver, an attack on one of your own armies that stays in place, a support that brings nothing to one of
  your armies, or a chain that replaces one under way. A chain under way whose
  order cannot run this season is flagged the same way: send the army a new
  order, or it risks losing its chain. Supporting another player's army is
  only recalled by a note, unless you can read its chain because one of its nobles
  is your hostage: the support is then judged as for your own armies.

### The orders

| Order | Syntax | Effect |
|---|---|---|
| Attack | `XXX A YYY` or `XXX A YYY n` | Enters `YYY` across a plain border, fighting if needed. With a free noble leading the army, `n` troops can be sacrificed to strengthen the attack (see below). |
| Defensive support | `XXX S YYY` | Strengthens the army that stays on `YYY`. |
| Offensive support | `XXX S YYY - ZZZ` | Strengthens the attack from `YYY` to `ZZZ`. |
| Maneuver | `XXX M DEST1 DEST2 …` | Peacefully moves the army, splits it among destinations or keeps it in place, without fighting (see below). |
| Pillage | `P XXX` | Degrades the territory's infrastructure and yields {{pillage_bonus}} R. Looped, `(P XXX)` pillages every season while the territory still carries an infrastructure that can be pillaged, then the chain moves on to the next order. |
| Transfer | `XXX T YYY N` | Sends `N` R to a node or an army within reach of your grid. |

What to remember:

- **An attack** targets a neighboring territory across a plain border; **a
  maneuver** one across a plain border, a marsh or a lake. A maneuver never
  fights: a group that arrives on a contested territory is sent back to its
  starting territory.
- **A support** strengthens an army of any player. A defensive support only
  counts if the supported army stays on its territory and does not attack.
  An attack on the supporting army, coming from anywhere but the target,
  **cuts** the support. A looping support, `(XXX S YYY)`, does not stop on a
  failure: a defensive support stays active while the supported army is on
  `YYY`, even if the support is cut or has no effect or the weather is bad, and
  the chain moves on to the next order as soon as the supported army has
  left `YYY` (moved away, dislodged or destroyed). A looping offensive support
  waits for the supported attack until it succeeds, or until the supported army
  has left `YYY`.
- **A maneuver** moves an army, or splits it into groups, without fighting: each
  destination is written `TER/N` (N troops) or `TER+` (all remaining troops),
  a bare `TER` meaning `TER/1`. Unassigned troops stay behind. Its groups only
  leave at the end of the turn; meanwhile the army has the strength of its
  remaining troops alone. The chain follows the group of the last listed
  destination. `BRI M ATL+` sends the whole army to ATL, `BRI M BRI+` keeps it
  in place. A chain starts its attack later by keeping the army in place first:
  `BRI M BRI+`, `BRI M BRI+`, `BRI A ATL` attacks ATL on the third turn.
- **A transfer** sends resources to a castle, a village or a supply depot, or
  to the army of another owner, within {{supply_range}} territories of your grid
  (the recipient's grid also counts when it is within {{supply_range}}
  territories of yours). The shortest path is computed as soon as you enter the
  order and drawn on the map; the transfer runs after the combats and the
  maneuvers. An army that is neither yours nor the recipient's and holds a
  territory of the path intercepts the convoy: the R are laid on the first such
  territory, where they form an ordinary stock. When you enter the order, a
  non-blocking warning (the army may move) flags a third army that already
  holds a territory of the path. The turn report details each transfer: the
  amount debited and credited, the interception territory and the house that
  holds it, or the reason it failed. The recipient and the house holding the
  interception territory see the arrival. An army that transfers does nothing
  else that turn.
- **A maneuver is not cancelled by an attack** on its starting territory: its
  remaining troops defend the territory, the departing ones do not count.

The details (nobles in a maneuver, transfer caps, edge cases) are in
appendix C.

---

## 3. Combat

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
- **Support** also crosses a marsh. It applies to supports, but also to the
  the retreat, supply, troop recruitment, plague
  protection, mills and fiefs: a fief does not extend across a lake or across
  mountains.
- **The maneuver** (`M`) is the only order that crosses a lake.
- Two territories that touch only at a point are linked by a lake (only the
  maneuver crosses it: a shortcut) or by mountains (nothing crosses).

Below, "neighbor" means a territory reached by support (a plain border or a
marsh); the attack and the maneuver state their own neighborhood.

### Who wins

A territory never holds more than one army. Its **strength** is:

- its **size** in troops;
- **+{{noble_command_bonus}}** if one of your free nobles stands on its
  territory;
- **+ each support**, worth the size of the supporting army (with the same
  noble bonus);
- in defense only, **+{{castle_defense_bonus}}** for an active castle or
  fortified village, and **+{{city_defense_bonus}}** for a city, the castle
  of a fief capital.

**The strongest wins, provided it is alone at the top.** A tie at the top is
a standoff: nobody gets in.

- Two armies attacking each other: the stronger dislodges the other.
- Attacks in a circle (A→B, B→C, C→A) all succeed if nothing stands in the
  way.
- An attack on your own army that stays in place is resolved like any other:
  if it is strictly the strongest, the attacked army is dislodged and
  retreats. Two of your armies attacking each other both fail.

### Retreating

The beaten army falls back whole to a neighboring territory, in this order
of preference:

1. an empty territory **anchored** to you: a member of one of your fiefs, or
   your capital;
2. another empty territory, with no active castle, that was not attacked
   this turn;
3. one of your neighboring armies, which absorbs it: the host army gains
   `N − 1` troops (1 if the beaten army has only one), so one troop is lost
   in the merge. Armies that are not famished come first, then the smallest.

With nowhere to go, the army is **destroyed**. Its nobles are then captured
by the enemy army there, and become its hostages.

> **Tip.** A fief always offers a safe fallback, even on a territory fought
> over this turn. The full tie-breaks are in appendix C.

### Control and occupation

- **Outside a fief, control is ephemeral.** A territory is yours as long as
  one of your armies stands on it. As soon as it leaves, the territory turns
  neutral again.
- **A fief is solid.** Its members stay yours even if an enemy army stops
  there: it **occupies** them without taking them. Only conquering the **fief's
  capital** brings down the whole fief at once, and only an army carrying a
  **free noble** conquers it (see "Fiefs"). An army without a noble occupies
  the capital without taking it.
- **A territory occupied by the enemy** cuts your supply grid and accepts no
  winter investment. Its stocks stay in place: you cannot reach them, and the
  occupier can consume them. In a fief, it pays no rent.
- **Your capital** stays yours, even when empty.

### Nobles in combat

Nobles follow their army in all its moves. They count neither in losses nor
in supply. The command bonus only comes from a noble **present** on the
territory: commanding from afar gives none.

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
2. **The rest comes from your grid.** Your grid is the set of your
   **nodes** (active castles and villages, supply depots, your capital outside a
   fief) linked together. A bare territory, or one holding only a mill, is not a
   node. An army is never a node. Two nodes are linked by a chain of at most
   **{{supply_range}} adjacent territories**, whoever controls them. Only a
   territory occupied by an army that is not yours (another player's or a
   neutral army) cuts the chain, and the same army stops the range. An army within **{{supply_range}} territories** of a node
   draws on **every stock of the grid**, nearest first; the range is the same
   from every node. A node the enemy occupies stays your node but belongs to no
   grid; a castle, village or depot that one of your armies occupies in enemy land is a
   node of yours too. An army first eats the stock of the territory it controls.

![A territory card: resources, army, nobles present](/rules/en/territory.webp)

Select an army or a source to see its supply line or zone. The treasury
summary shows the projected famine risk. The "Grid" and "Supply lines" layers of
the legend show every player's grid and, for each army, where its rations come
from; the line, made of dots, ends on the army icon: filled dots mean the army is supplied, hollow dots that it is short of rations (a received/demanded pastille in red and a crossed-out loaf), fine grey dots that it needs no supply, and a cut line is interrupted on both sides of the enemy army, with a bar at each end. Colour only tells the house.

### Income and production

- **Seigneurial rent.** Each action season, a territory of your fief yields
  {{seigneurial_rent}} R, +1 R if it carries a village, +1 R if it is the
  fief's capital. It is paid directly **onto the fief's capital**: it cannot be
  intercepted. A fief territory occupied by the enemy pays no rent while the
  occupation lasts; if an adversary occupies the **fief's capital**, the whole
  fief's rent is lost. It is doubled by the seigneurial tax and by an Abundant
  harvest, and removed by the Bad harvest calamity.
- **Occupation income.** A territory occupied by one of your armies yields
  {{seigneurial_rent}} R (+1 R if it carries a village) to your capital,
  **if one of your nobles** is present on it. It also applies to an enemy
  fief's territory or an enemy capital you occupy; it does not add to the rent
  of a territory of your own fief. Your capital outside a fief pays without a
  noble as long as no enemy army occupies it. It is not doubled by the tax; it
  is doubled by an Abundant harvest and removed by the Bad harvest calamity.
- **Production.** Villages and mills produce each action season **into their
  own stock**, without reaching any capital. It is doubled by Fair weather and
  removed by the Bad weather calamity. Stocks are part of production: they only
  move to feed an army, through a transfer order (`T`) or in winter. When an
  army occupies a territory, it can consume or ship the stock there, whoever
  owns the territory; it does not move in winter, and the territory's owner
  cannot reach it while the occupation lasts.
  - **Villages.** A village has a level from 0 (ruin) to
    {{village_max_level}}. It produces {{village_production}} R per level.
  - **Mills.** A level `N` mill produces `N` R. It pours its output into the
    nearest village, otherwise the nearest castle, **ruins excluded**, within
    {{supply_range}} territories, provided it has the same allegiance (yours,
    or neutral for a neutral mill). Otherwise it keeps it on its own territory.
    The tithe diverts it.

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
> closer to a source, split it, or send it food. The groups a
> maneuver creates stay famished until the next supply, but each one, being smaller,
> is easier to feed.

### Infrastructure and pillage

A territory carries a single infrastructure. A castle, a fortified village
and a supply depot only work while **active**: members of a fief, a player's
capital, or held by an army. Otherwise they are **inert**.

| Infrastructure | Role | If pillaged |
|---|---|---|
| Castle | Defense +{{castle_defense_bonus}}, source, receives its fief's rent if it is its capital | Falls into ruin |
| Village | Produces {{village_production}} R per level into its stock, +1 R to its territory's rent | Loses 1 level (0 = ruin) |
| Fortified village | Like a village, plus a castle's defense | Its wall falls |
| Mill | `N` R per season | Loses 1 level, disappears at level 1 |
| Supply depot | Grid territory, receives a resource in the winter handout | Disappears |

A ruin cannot be pillaged and produces nothing. The stock of a pillaged
infrastructure is added to the pillager's loot.

---

## 5. Winter: build and invest

![The winter orders panel](/rules/en/winter.webp)

In winter, you fill in a sheet of direct orders, without chains. The main
investments:

| To… | Order | Cost |
|---|---|---|
| Recruit a troop | `R T XXX` | {{costs.troop}} R |
| Dismiss a troop | `D T XXX` | free |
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

- **You pay with the stocks nearest to the target.** The cost is taken from the
  stock of the target territory, then from the sources of the grid that holds or
  reaches the target (with or without a capital) by increasing distance; a node
  of another grid pays nothing, and a build or recruit order whose target is
  outside all of your grids is refused;
  the last resource of a village or castle is taken only as a last resort. If
  the total falls short, the order is refused and nothing is taken.
- **You only build at home.** The territory must be controlled by you, and
  not occupied by the enemy.
- **Gifts go first.** All `G` orders are paid before the other management
  orders, and the R given only arrive once every `G` has been paid: a gift
  funds its recipient's spending, but cannot be given on the same winter.
- **Stocks go to the capital, then melt.** Each village and each castle other
  than the capital keeps 1 R; the rest goes to its fief's capital (or to your
  capital outside a fief) if it is in the same grid; a castle or village that
  your grid does not link to its capital, or a ruined village, keeps its stock. The capital's stock is then handed out, 1 R at a
  time, to the empty castles, villages and depots of your grid, nearest first,
  so that each keeps a resource (until the capital has only 1 R left). Each
  castle, village, mill and depot finally keeps only its stock divided by
  {{winter_stock_divisor}}, rounded up (5 R becomes 3 R). A territory occupied
  by the enemy neither receives nor sends anything back, and neither does a node
  outside the capital's grid.
- **The map shows the spending.** Each debited stock carries a `-X (Y)` tag
  (`X` R spent, `Y` the order line number), and the order sheet writes
  `X/Y R spent · Y-X R left in stock`; two collapsible sections detail who pays
  each line and what becomes of each stock at the end of the winter (repatriation,
  handout, half rounded up).
- **Prosperity is born from losses.** Every {{prosperity_loss_threshold}} R
  lost over the winter, across the whole map, founds or grows a village near
  where the stock was lost.
- **The troop cap bounds your army.** You keep at most {{troop_cap.per_noble}}
  troops per noble, plus {{troop_cap.per_territory}} per territory of your fiefs
  or your capital (occupied or not), plus a bonus per fief by rank ({{troop_cap.fief_rank.barony}} for a barony,
  {{troop_cap.fief_rank.county}} for a county, {{troop_cap.fief_rank.marquisate}}
  for a marquisate, {{troop_cap.fief_rank.duchy}} for a duchy), plus
  the guard of the king ({{troop_cap.king_guard}}), of the queen
  ({{troop_cap.queen_guard}}) and of the pope ({{troop_cap.papal_guard}}) when your
  house owns them and they are out of the dungeon. Hostages count for their own
  house, nobles in a dungeon count for nobody; a regent cumulates the queen's and
  the king's guard. A troop beyond the cap cannot be recruited (`R T` is refused,
  `troop_cap_reached`). The `troops/cap` counter appears in the treasury bar and
  on the winter sheet, where it follows what you type.
- **Troops in excess are marked, then vanish.** If your total exceeds the cap
  when winter opens (a noble dead or jailed, a fief lost), the troops in excess
  are marked on the map, visible to everyone. During the winter you can raise the
  cap (recruit a noble with `R N`, found or annex a territory, play a royal or
  papal dignity) or dismiss troops yourself with `D T XXX` (one line per troop,
  no refund; the last troop of an army led by a free noble cannot be dismissed):
  you can dismiss on one side then recruit on the other, in the order of the
  sheet. On the map, an army's "−n" badge follows your sheet (what would still be
  demobilized), a "+X" or "−X" badge sums up the recruitments and dismissals of a
  territory, and the sheet lists the armies concerned. At the end of winter the troops still in excess vanish, without
  turning neutral. They are taken in this order: armies without a noble first,
  the farthest from your supply grid first, then the farthest from the capital of
  their fief, then from your capital, then by territory trigram; armies led by a
  noble come last and always keep one troop.

Candidacies for elections are not declared on the winter sheet but during the
call to candidacies, which comes before it (section 1). Winter takes only the
votes: a `K` line is refused there.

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

- **Draw**: `T N`, once per action season (in the special cards field).
- **Recruit**: `R N CCC XXX` brings the noble of card `CCC` onto `XXX`, which
  must be a castle or village of yours, with one of your armies. The noble
  can give orders from the next season on. He arrives with the army: if that
  army is ordered to move (a maneuver included) the same season, the noble
  follows it, according to his noble markers if he has any, otherwise to the
  last territory of the maneuver. With `R N CCC XXX EON` you play the
  Chevalier d'Éon card at the same time: `CCC` must be a lady, who appears
  under a male identity (see "Dignities").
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

### Marriages and alliances

![The lineage and alliances tree](/rules/en/lineage.webp)

Two free, unmarried nobles of different sexes and of two different players
marry in winter if **each player** writes the order: `M N NNN MMM` on one
side, `M N MMM NNN` on the other. Without the matching order, the marriage
is refused.

A bishop, a cardinal or the pope cannot marry while holding the title.
Marriages are concluded before elections: a man who is both betrothed
(matching orders) and a candidate is married first, his candidacy is withdrawn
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
else's; the Chevalier d'Éon card is the exception: it is played with the
lady's noble card, at recruitment. A dignity is worth no influence point: its value lies in its effects.

- **The bastard** (`BAS`) is played on any noble. It raises your noble cap,
  closes the line of succession, cannot be king, and its marriage is not an
  alliance.
- **Ladies' dignities** are only played on a lady, who carries at most one
  visible and one hidden. A **blocked** dignity forbids marriage; a **free**
  dignity allows it.

| Dignity | Code | Marriage | Effect |
|---|---|---|---|
| D'Arc | `ARC` | Blocked | +1 strength to the army she commands. |
| Castellan | `CTL` | Free | In a castle, after each resolution, reveals the current chain of every army on the fiefs of the castle's owner; the chain stays known and is refreshed each turn until it is obsolete; a chain that ends during the resolution is known for that turn. |
| Abbess | `ABB` | Blocked | Tied to a region: reveals the chains issued there. |
| Herbalist | `HRB` | Blocked | Shields her territory and its neighbors from plague; her army eats 2 rations less. |
| Astrologer | `AST` | Free | Shows 4 upcoming calamities; `D A NNN CAL` strikes one off per winter. |
| Chevalier d'Éon | `EON` | Free (with a woman) | Hidden: played with the lady's card (`R N CCC XXX EON`), she appears as a man; only you know her identity. In a castle or a village, after each resolution she reveals the current chain of every army in her region (same mechanism as the Castellan). |
| Correspondent | `COR` | Free | Hidden: as a player's hostage, reveals the orders they give this turn. |
| Spy | `ESP` | Free | Hidden: as a player's hostage, she shows you their whole hand in the turn report ("Hands seen by your spy" section). |
| Poisoner | `EMP` | Free | Hidden: enemy armies in her region eat 1 ration more. |
| Witch | `SOR` | Free | Hidden: `D S NNN CAL` steers a calamity toward her region. |
| Enchantress | `ENC` | Free | Hidden: `D E NNN CAL` keeps a calamity away from her region. |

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
with `K R NNN` during the call to candidacies (a man, free or hostage, holding a fief, not excommunicated, neither bishop, cardinal nor pope), then vote in winter with
`V R NNN`, for a declared candidate. With no declared candidate, the election does not take place and the throne stays vacant. Each titled noble gives one vote to their player. The winner must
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

- **Candidacy**: `K E NNN BBB` during the call to candidacies, where `BBB` is
  the bishopric's seed village. The candidate is an unmarried,
  non-excommunicated man, free or hostage (not in a dungeon). One candidacy per
  election and per player. If a candidate marries, is captured or is
  excommunicated during winter, his candidacy is withdrawn.
- **Vote**: `V E NNN BBB` in winter, for a declared candidate. Your player weighs 1 vote per village or castle held in
  the bishopric (2 for the seed village), plus 1 per bishop, 2 per cardinal,
  3 for the pope and 1 per abbess of that bishopric.
- The best-placed candidate wins, if alone at the top. Otherwise, or if nobody
  declared, the seat stays vacant until the next winter; the report notes it.

### Cardinals and the pope

A **cardinal** is a promoted bishop, in one of two ways: through the `CAR`
card (`D N NNN CAR`), effective at once, or through the bid `N C NNN [R]`,
effective at the end of winter. The minimum price is {{religion.cardinal_cost}} R,
and you may bid more (`N C NNN 12`), once per winter. The number of cardinals is capped according
to the number of players: the highest bids take the free places and each winner
pays its own bid. If equal bids contest the last place, they all fail, nothing
is paid, and the place stays vacant.

As soon as 2 cardinals are in play and the papal throne is empty, a
**conclave** opens. Candidates are bishops or cardinals (`K P NNN`, declared
during the call to candidacies). Only cardinals vote in winter, one vote each
(`V P NNN`), for a declared candidate. The winner needs **more than half**
of all cardinals.

Votes are public: the winter report gives, for each election, the votes of
each candidate and, for each house holding votes, the candidate it chose (or
that it did not vote).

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
field, without a noble. They resolve before army orders. Then your hand refills
by itself, up to {{special_orders.draw_orders_limit}} cards per action season
across all decks, after your discards (`D C`) and the cards played. Nothing is
drawn in winter.

The deck grows with the table: its sizes are given below.

| Players | Bonus cards | Calamities | Deck | Calamities per season (max) |
|---|---|---|---|---|
{{special_orders.deck_rows}}

Bonus cards held in hand are out of the draw pile: the deck is sized so that
bonus cards always remain to draw. The number of calamities that can be
scheduled per season is at most one region out of
{{special_orders.slot_region_ratio}}, the map having one more region than
players (rounded up). Every type of card appears at
least once in the deck, even at a small table.

<a id="rules-calamities"></a>

### Calamities

| | Calamity | Effect on its region |
|---|---|---|
| <img src="/icons/reaper-scythe.svg" width="22" alt=""> | Plague | Divides armies by {{special_orders.effects.plague_army_divisor}} and can kill nobles. |
| <img src="/icons/raining.svg" width="22" alt=""> | Bad weather | Blocks moves leaving or entering the region (except defensive support); mills and villages produce nothing. |
| <img src="/icons/desert-skull.svg" width="22" alt=""> | Bad harvest | Removes terrain rations, seigneurial rent and occupation income. |

A calamity met while drawing is set aside for the following year, within the
slots of the year (three times the slots of a season, see the table above);
beyond that it is discarded. In winter each calamity set aside receives its
season and its region, which you do not know in advance: at the start of each
action season only the calamities striking that season are announced, so that
you can cancel them with your cards.

<a id="rules-bonus-cards"></a>

### Bonus cards

| | Card | Order | Effect |
|---|---|---|---|
| <img src="/icons/sun.svg" width="22" alt=""> | Fair weather | `P FW XXX` | Cancels bad weather; otherwise doubles the region's mill and village output. |
| <img src="/icons/wheat.svg" width="22" alt=""> | Abundant harvest | `P AH XXX` | Cancels a bad harvest; otherwise doubles the region's rations, seigneurial rent and occupation income. |
| <img src="/icons/uprising.svg" width="22" alt=""> | Revolt | `P RV TER` | Raises rebels, or turns a famished army (see below). |
| | Tax | `P TX …` / `P DI …` | Seigneurial tax, royal tax or tithe. |
| | Tunnel | `P SO …` | Frees a noble, or lets an attack ignore walls. |
| | Ambush | `P EM AAA BBB` | If the attack wins, captures a noble of the beaten army. |
| | Slaughter | `P BO AAA BBB` | The adversaries of the attack lose troops, whether it succeeds or not. |
| | Reinforcement | `P RF TER` | Adds {{special_orders.effects.reinforcement_troops}} troop(s) to the army on `TER`, yours, an opponent's or a neutral army. Free, applied before the orders resolve; ignores the troop cap. |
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
  the seigneurial rent of one of your fiefs for the season.
- **Royal tax** (`P TX KKK XXX`, by the king): creates for you the same amount
  as the rent of a fief that is not yours.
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

**Slaughter.** `P BO AAA BBB` designates the attack from `AAA` to `BBB`, yours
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

## 9. End of game and victory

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
| `XXX A YYY` | Attack or move to a territory across a plain border |
| `XXX A YYY n` | Attack with a sacrifice of `n` troops |
| `XXX S YYY` | Defensive support of the army on `YYY` |
| `XXX S YYY - ZZZ` | Offensive support of the attack `YYY` → `ZZZ` |
| `XXX M DEST1 DEST2 …` | Maneuver: `DEST` = `TER`, `TER/N` or `TER+`, then `*` or `*NNN` to send nobles there |
| `P XXX` | Pillage |
| `XXX T YYY N` | Transfer of `N` R |
| `( … )` | Loop line: stays on its order until it is done |

**Noble cards** (any season)

| Syntax | Order |
|---|---|
| `R N CCC XXX [EON]` | Recruit the noble of card `CCC` on `XXX` (with `EON`: the lady `CCC` appears under a male identity) |
| `C N HHH CCC` | `HHH` claims `CCC`'s titles (`CLM` card) |
| `D N NNN CCC` | Grant dignity `CCC` to `NNN` (`ABB` also takes a region) |

**Special cards** (spring, summer, autumn)

| Syntax | Card |
|---|---|
| `T N` | Draw a noble card (once per turn, hand not full) |
| `D C KIND` · `D C CCC` | Discard a special card · a noble or dignity card from your hand |
| `P FW XXX` · `P AH XXX` | Fair weather · Abundant harvest, on a region's seed village |
| `P RV TER` | Revolt |
| `P TX XXX` · `P TX HHH XXX` · `P TX KKK XXX` | Seigneurial tax · by the holder · royal tax |
| `P DI HHH XXX` · `P DI HHH` | Tithe on a bishopric · the pope's tithe |
| `P FQ HHH TER` · `P PQ HHH TER` | Appeasement: free rite · paid |
| `P SO NNN` · `P SO AAA - BBB` | Tunnel: escape · attack under the walls |
| `P EM AAA BBB` | Ambush |
| `P BO AAA BBB` | Slaughter |
| `P RF TER` | Reinforcement |
| `P AS HHH NNN` | Assassination (also in winter) |
| `P JU HHH` | Justice (also in winter) |

---

<a id="rules-winter-orders"></a>

## Appendix B — Winter orders

| Syntax | Order | Main condition | Cost |
|---|---|---|---|
| `R N CCC XXX [EON]` | Recruit a noble | castle or village of yours, with one of your armies; `EON`: a lady and the `EON` card in hand | 0 |
| `C N HHH CCC` | Claim | `CLM` card; `HHH` recruited during a marriage with `CCC` | 0 |
| `D N NNN CCC` | Grant a dignity | card in hand | 0 |
| `R T XXX` | Recruit a troop | one of your free nobles on `XXX` or next to it | {{costs.troop}} |
| `D T XXX` | Dismiss a troop of the army on `XXX` | one of your armies on `XXX`, which keeps one troop if a free noble leads it | 0 |
| `C M XXX` | new: empty territory next to a castle or village; level 3 at most | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} |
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
| `K R NNN` | Candidacy for the throne (call to candidacies) | vacant throne | 0 |
| `K E NNN BBB` | Candidacy for a bishopric (call to candidacies) | vacant bishopric | 0 |
| `K P NNN` | Candidacy in the conclave (call to candidacies) | at least 2 cardinals | 0 |
| `V R NNN` · `V E NNN BBB` · `V P NNN` | Vote for a declared candidate (throne, bishopric, conclave) | open election | 0 |
| `N C NNN [R]` | Bid to promote your bishop to cardinal | bid `R` (optional) | {{religion.cardinal_cost}} min. |
| `X E NNN` · `X L NNN` | Excommunicate · lift the excommunication | pope | 0 |
| `X D NNN` | Dissolve a marriage | pope and a spouse's request | 0 |
| `Q HHH NNN` | Inquiry | cardinal or pope, one per winter | 1 to 5 |
| `J HHH NNN` | Trial | two cardinals on the same target | 0 |
| `D A NNN CAL` | Strike off an announced calamity | Astrologer, one ritual per noble and per winter | 0 |
| `D S NNN CAL` | Witch's ritual | one ritual per noble and per winter | 0 |
| `D E NNN CAL` | Enchantress's ritual | one ritual per noble and per winter | 0 |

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

## Appendix C — Edge cases

### Chains and orders

- **Offensive support of one of your armies.** If it opens the chain, your
  supported army must have the announced attack as its current order.
- **Defensive support.** Any army that does not leave its territory receives
  it, including an army maneuvering in place, supporting, pillaging or with No Orders. An
  army that attacks gives it up, even if its attack fails.
- **Maneuver.** `XXX M DEST [DEST …]`, where `DEST` is written `TER`,
  `TER/N` or `TER+`, optionally followed by `*NNN` (one noble) or `*` (all
  remaining nobles). `TER` is across a plain border, a marsh or a lake from `XXX`, or equal to `XXX`. A bare `TER`
  means `TER/1`, `TER/N` sends `N` troops (`N ≥ 1`), `TER+` sends all the
  troops not assigned to the other destinations. Only one `+` is allowed, on
  the last destination. Unassigned troops stay behind when there is no `+`; a
  repeated destination adds up its troops (`YYY/2 YYY` = `YYY/3`). Examples:
  `BRI M ATL+` (the whole army), `BRI M ATL/2` (two troops, the rest stays),
  `BRI M ATL/2 BRI+` (the chain stays with the rest), `BRI M ATL/2*HUG NOR+`
  (HUG leaves with the two troops sent to ATL).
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
- **Self-capture.** An army can attack your own empty castle to move in,
  without the castle's defense pushing it back.
- **Transfer.** The recipient is an active castle or village, a supply depot,
  or the army of another owner (player or neutral); your own armies and
  territories are refused. Out of range, the order is invalid. The amount is capped at
  `{{cost_base}}^(N − 1)` for an army of `N` troops. As a loop, a short stock
  sends what is left and ends the order.
- **Bad weather.** A move blocked by bad weather does not break the chain:
  the line waits for the next season.

### Combat

- An attack on a territory held by your army is a combat like any other.
- A repelled attack still blocks its destination, unless it lost a
  head-to-head.
- A ruined castle gives no defense, even as a fief capital.
- **Sacrifice** (`XXX A YYY n`): an army led by one of your free nobles can
  wager `n` troops (at most the army size, otherwise the stake is cut to that
  size with a warning). They add to the attack's force, but not to its supports'.
  If the attack fails, the `n` troops are lost. If it wins, you lose only the
  troops needed to win, at most `n`: none if the attack would have won without
  the stake. An army reduced to zero disappears; its noble is captured by the
  attacked army if it holds its territory and has a noble, and dies otherwise.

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
- Without a capital, each territory pays its occupation income to the nearest castle,
  otherwise to the nearest village.
- A neutral mill feeds the nearest neutral village, otherwise the nearest
  neutral castle, otherwise produces on its own territory. The army that takes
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
- **Chevalier d'Éon**: recruited with the lady's card, she appears as a man.
  Once unmasked (by capture, inquiry, or a Claim
  targeting her marriage), she is excommunicated ex officio.
- **Witch**: `D S NNN CAL` makes the first calamity of kind `CAL` (`PE`,
  `MT` or `FA`) drawn this winter strike her region; she acts even from a
  dungeon. Once unmasked, she is excommunicated.
- **Enchantress**: `D E NNN CAL` keeps the first calamity of kind `CAL` drawn
  this winter away from her region; she acts even from a dungeon. If the Witch
  targets the same region and kind, the Witch wins. Once unmasked, she is
  excommunicated.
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
- Reinforcement: refused, and the card is kept, if `TER` holds no army.
  Troops above the cap are demobilized at the next winter.
- Card resolution order: Tunnel, then Assassination, then Justice.

---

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
