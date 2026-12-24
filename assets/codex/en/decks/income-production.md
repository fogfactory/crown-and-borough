---
kind: deck
id: income-production
title: Income and production
summary: "Where resources come from: fief rent, occupation, villages and mills."
journey: feeding-armies
position: 4
minutes: 3
prerequisites: [supply-grid]
concepts: [fief, occupation]
---
kind: slide
id: seigneurial-rent
title: Fief rent
why: "Fief rent cannot be intercepted, but losing the capital loses the whole fief's rent: garrison it."
cites: [rules-income]
concepts: [fief]
---

Each action season, a **fief** territory yields **{{seigneurial_rent}} R**, +1 R
with a village, +1 R for the fief's capital.

- It is paid **to the capital** of the fief: it cannot be intercepted.
- A territory **occupied** by the enemy pays nothing.
- Capital occupied: the rent of the **whole fief** is lost.

---
kind: slide
id: occupation-income
title: Occupation income
why: "Occupying with a noble earns you the rent and denies it to its owner."
cites: [rules-income]
concepts: [occupation]
---

A territory **occupied** by your army yields {{seigneurial_rent}} R (+1 R with a
village) to **your capital**, if one of your **nobles** is on the territory.

It also works on a territory of an opposing fief. It does not add to the rent
of a fief of the same player.

---
kind: slide
id: villages-and-mills
title: Villages and mills produce
cites: [rules-income, rules-infrastructures]
concepts: [supply-grid]
---

| | Production per action season |
|---|---|
| ![](/rules/icons/village.webp) Village | {{village_production}} R per level, in its stock |
| ![](/rules/icons/mill.webp) Mill of level `N` | `N` R, paid to the nearby village or castle |

Stocks only move to **feed an army**: transfer `T`, or winter. An army that
occupies a territory can **consume** the stock found there.
