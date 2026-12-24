---
kind: deck
id: supply-grid
title: The supply grid
summary: Where an army's food comes from, and how to cut it.
journey: feeding-armies
position: 2
minutes: 4
prerequisites: [army-cost]
concepts: [supply-grid, ration, occupation]
---
kind: slide
id: supply-points
title: Supply points
cites: [rules-supply-network, rules-infrastructures]
concepts: [supply-grid]
tracks: [diplomacy, fief]
---

| | Supply point |
|---|---|
| ![](/rules/icons/castle.webp) | Castle |
| ![](/rules/icons/village.webp) | Village |
| ![](/rules/icons/depot.webp) | Supply depot |
| ![](/rules/icons/castle-capital.webp) | Capital outside a fief |

It must be **active**: part of a fief, a capital, or held by an army.
Otherwise it is **inert**.

---
kind: slide
id: grid-range
title: The grid and its range
cites: [rules-supply-network]
concepts: [supply-grid]
tracks: [diplomacy, fief]
image: "/rules/{lang}/territory.webp"
image_alt: A fief whose grid is cut by an enemy army
---

The grid links points at most **{{supply_range}} territories** apart.

An army within {{supply_range}} territories of one of them draws from **all the
stocks** of the grid, nearest first. It eats the stock of its own territory first.

---
kind: slide
id: cut-the-grid
title: Cutting the grid
why: "An army on your rival's path starves them without a fight. Check your own routes for the same trap."
cites: [rules-supply-network]
concepts: [supply-grid, occupation]
tracks: [diplomacy, fief, veteran]
check:
  question: "An enemy army sits on the **only** path between your army and your castle. What happens to supply?"
  options:
    - "Nothing changes: the grid goes around."
    - "The enemy army eats the castle's stock."
    - "The link is cut: the castle is no longer in range."
  answer: 2
  explain: "An enemy or neutral army cuts the link and stops the range. A point occupied by the enemy leaves the grid."
---

An **enemy or neutral** army on the path **cuts the link**.

A point **occupied by the enemy** leaves the grid. A castle, village or depot
that an army occupies in enemy land joins **its occupier's** grid.

Cutting a rival's grid leaves them famished without fighting.

---
kind: slide
id: foresee-famine
title: Seeing famine coming
why: "The estimate ignores cards and last-minute transfers: keep a margin."
cites: [rules-supply-network]
concepts: [supply-grid]
tracks: [veteran]
---

The treasury summary shows the **expected famine risk**.

It is an estimate: it replays the end-of-turn supply with your orders **as
written**. It does not foresee cards to come, nor a last-minute transfer or
maneuver.

It is never shown in winter.
