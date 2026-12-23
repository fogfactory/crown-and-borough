---
kind: deck
id: move-and-take
title: Moving and holding territories
summary: Read the map, advance one square and understand who controls what.
journey: first-turn
position: 4
minutes: 4
prerequisites: [orders-chain]
concepts: [trigram, control, occupation, fief]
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
title: Advancing one square
cites: [rules-combat, rules-borders]
concepts: [trigram]
---

Toward a **free square**, an army advances without fighting.

```text
ROS A BOI
```

**One square at most per season**, across a plain border. A held square
triggers a combat.

---
kind: slide
id: ephemeral-control
title: Outside a fief, control is fleeting
cites: [rules-control]
concepts: [control, fief]
check:
  question: "Your army leaves a territory that belongs to no fief. Who does it belong to afterward?"
  options:
    - "To nobody: it turns neutral as soon as the army leaves."
    - "To you, as long as nobody takes it."
    - "To the nearest army."
  answer: 0
  explain: "Outside a fief, a square belongs to a player as long as one of their armies stands there, and turns neutral as soon as it leaves."
---

**Outside a fief**, a square is yours **as long as one of your armies stands on
it**. When it leaves, the square turns neutral.

**Fiefs**, founded in winter, make your control lasting.

---
kind: slide
id: solid-fiefs
title: A fief is solid
cites: [rules-control]
concepts: [fief, occupation]
---

The squares of a fief ![](/rules/icons/shield-fief.webp) **stay with their owner**, even when
occupied.

Only taking the **fief's capital** brings it down, and it takes an army with a
**free noble** ![](/rules/icons/noble.webp). The fief then passes whole to the conqueror,
influence point included.

---
kind: slide
id: occupied-squares
title: What occupation changes
cites: [rules-control]
concepts: [occupation]
---

A greyed shield ![](/rules/icons/shield-grey.webp) marks a square **occupied by the enemy**. It:

- cuts your **supply**;
- refuses any **winter investment**;
- pays **no rent**;
- keeps its stocks, which the occupier can consume.

