---
kind: deck
id: move-and-take
title: Moving and holding territories
summary: Read the map, move onto a square, and understand who controls what.
journey: first-turn
position: 4
minutes: 5
prerequisites: [orders-chain]
concepts: [trigram, control, occupation, fief]
---
kind: slide
id: read-the-map
title: Reading the map
cites: [rules-map]
concepts: [trigram]
---

- A **territory** bears the name of a commune and a three-letter code, its
  **trigram** (`ROS`, `BOI`…), which orders use.
- The **terrain** is read from the symbols on the square: grass for plain,
  trees for forest, arcs for hill, peaks for mountain, reeds for marsh. It
  feeds the army standing there.
- A **dotted border** is a plain border: attack, support and maneuver cross
  it.
- A border **decorated with icons** limits what crosses it: dense marsh, lake,
  mountains.

---
kind: slide
id: advance-one-square
title: Advancing one square
cites: [rules-combat, rules-borders]
concepts: [trigram]
---

An army that **attacks** a neighboring square only has a fight if the square is
held by another army. Toward a **free square**, it simply advances.

```text
HUG
ROS A BOI
```

- The army advances **one square at most per season**.
- An attack only crosses a **plain border**; only a maneuver crosses a lake.
- A square never holds more than one army.

If the square is held, a combat begins: it is the subject of the next journey.

---
kind: slide
id: ephemeral-control
title: Outside a fief, control is fleeting
cites: [rules-control]
concepts: [control, fief]
check:
  question: "Your army leaves a territory that belongs to no fief. Who does it belong to afterward?"
  options:
    - "To you, as long as nobody takes it."
    - "To nobody: it turns neutral as soon as the army leaves."
    - "To the nearest army."
  answer: 1
  explain: "Outside a fief, a square belongs to a player as long as one of their armies stands there, and turns neutral as soon as it leaves."
---

**Control** of a territory belongs to the player who leads the fief it is part
of. **Occupation** is the presence of an army on the square.

**Outside a fief**, a square is yours **as long as one of your armies stands on
it**. As soon as it leaves, the square turns neutral.

This is why fiefs exist: they make your control **lasting**. They are founded
in winter (journey "Winter: building").

---
kind: slide
id: solid-fiefs
title: A fief is solid
cites: [rules-control]
concepts: [fief, occupation]
---

The members of a fief **stay with their owner**, even when held by an enemy
army.

Only the conquest of the **fief's capital** brings it down, and it takes an
army with a **free noble**. Without a noble, the army occupies the capital
without taking it.

When a fief falls, it passes whole to the conqueror, along with its influence
point: this is why people fight.

---
kind: slide
id: occupied-squares
title: What occupation changes
cites: [rules-control]
concepts: [occupation]
---

A square **occupied by the enemy**:

- **cuts the supply grid** of its owner;
- accepts **no winter investment**;
- pays **no rent** if it is in a fief;
- keeps its stocks in place, but the owner cannot reach them and the occupier
  can consume them.

An occupied castle, village or depot joins the occupier's grid.

Occupying a rival's square is therefore a weapon, even without taking their
fief.
