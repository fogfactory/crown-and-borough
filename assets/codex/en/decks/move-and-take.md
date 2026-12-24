---
kind: deck
id: move-and-take
title: Moving and holding territories
summary: Read the map, advance one territory and understand who controls what.
journey: first-turn
position: 4
minutes: 6
prerequisites: [orders-chain]
concepts: [trigram, control, occupation, fief, maneuver]
---
kind: slide
id: read-the-map
title: Reading the map
cites: [rules-map]
concepts: [trigram]
image: "/rules/{lang}/map-reading.webp"
image_alt: Terrain and borders of the map
---

Each territory bears a commune name and a three-letter **trigram**, used in
orders. Terrain feeds the army standing there.

A **dotted** border lets everything cross. A border with **icons** (dense
marsh, lake, mountains) limits what passes.

---
kind: slide
id: advance-one-square
title: Advancing one territory
cites: [rules-combat, rules-borders]
concepts: [trigram]
---

Toward a **free territory**, an army advances without fighting.

```text
ROS A BOI
```

**One territory at most per season**, across a plain border. A held territory
triggers a combat.

---
kind: slide
id: maneuver-basics
title: "Maneuvering: moving without fighting"
cites: [rules-maneuver, rules-orders-table]
concepts: [maneuver]
tracks: [diplomacy]
image: /codex/maneuver.svg
image_alt: "An army of 6 troops splits between Boisrond (2 troops) and Beaufort (4 troops)"
check:
  question: "An army of 6 troops receives `ROS M BOI/2 BEA+`. How many troops go to Beaufort?"
  options:
    - "2 troops"
    - "4 troops"
    - "6 troops"
  answer: 1
  explain: "`BOI/2` sends 2 troops to Boisrond; `BEA+` sends all the remaining troops, that is 4, to Beaufort."
---

`M` moves an army **without fighting**, or **splits** it into groups.

```text
ROS M BOI/2 BEA+
```

- `TER`: 1 troop · `TER/N`: N troops · `TER+`: all remaining troops.
- Unassigned troops **stay** where they are.


---
kind: slide
id: maneuver-arrival
title: Nobles, chain and arrival
why: "A group sent onto a held or contested territory goes back to where it started: you lose the season."
cites: [rules-maneuver]
concepts: [maneuver]
tracks: [diplomacy, veteran]
---

Groups **leave at the end of the turn** and arrive **at the same time**:

- empty, uncontested territory: the group settles there;
- allied army: it joins it;
- territory held by the enemy, taken or contested: it **goes back** to its
  starting territory.

The **chain follows** the group of the last destination, with the unassigned
nobles. `*NNN` sends a noble elsewhere.

---
kind: slide
id: ephemeral-control
title: Outside a fief, control is fleeting
why: "Outside a fief, a conquered territory is lost as soon as you leave it."
cites: [rules-control]
concepts: [control, fief]
tracks: [diplomacy, veteran]
check:
  question: "Your army leaves a territory that belongs to no fief and is not your capital. Who does it belong to afterward?"
  options:
    - "To nobody: it turns neutral as soon as the army leaves."
    - "To you, as long as nobody takes it."
    - "To the nearest army."
  answer: 0
  explain: "Outside a fief, a territory belongs to a player as long as one of their armies stands there, and turns neutral as soon as it leaves."
---

**Outside a fief**, a territory is yours **as long as one of your armies stands on
it**. When it leaves, the territory turns neutral.

**Fiefs**, founded in winter, make your control lasting.

---
kind: slide
id: solid-fiefs
title: A fief is solid
why: "Only taking a fief's capital with a free noble brings it down: garrison your capitals."
cites: [rules-control]
concepts: [fief, occupation]
tracks: [diplomacy, veteran]
---

The territories of a fief ![](/rules/icons/shield-fief.webp) **stay with their owner**, even when
occupied.

Only taking the **fief's capital** brings it down, and it takes an army with a
**free noble** ![](/rules/icons/noble.webp). The fief then passes whole to the conqueror,
influence point included.

---
kind: slide
id: occupied-squares
title: What occupation changes
why: "An occupied territory pays no rent and cuts your supply: retake it first."
cites: [rules-control]
concepts: [occupation]
tracks: [veteran]
---

A greyed shield ![](/rules/icons/shield-grey.webp) marks a territory **occupied by the enemy**. It:

- cuts your **supply** (see the journey "Feeding your armies");
- refuses any **winter investment**;
- pays **no rent**;
- keeps its stocks, which the occupier can consume.

