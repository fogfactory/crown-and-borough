---
kind: deck
id: strongholds
title: Strongholds and pillage
summary: The infrastructure of a territory, when it works and how it is pillaged.
journey: support-and-standoffs
position: 5
minutes: 3
prerequisites: [supply-grid]
concepts: [pillage, supply-grid]
---
kind: slide
id: infrastructures
title: Infrastructure
cites: [rules-infrastructures]
concepts: [supply-grid]
tracks: [diplomacy]
---

A territory holds **a single** infrastructure.

| | Role |
|---|---|
| ![](/rules/icons/castle.webp) Castle | defends, supply point; **city** if a fief's capital |
| ![](/rules/icons/castle-capital.webp) Capital | the player's starting castle |
| ![](/rules/icons/village.webp) Village | produces resources per level |
| ![](/rules/icons/village-fortified.webp) Fortified village | a village that defends like a castle |
| ![](/rules/icons/mill.webp) Mill | `N` R per season |
| ![](/rules/icons/depot.webp) Depot | extends the grid |

---
kind: slide
id: active-inert
title: Active or inert
why: "An inert castle gives neither defense nor supply: keep it in a fief or garrisoned."
cites: [rules-infrastructures]
concepts: [supply-grid]
tracks: [fief, veteran]
---

A castle, a fortified village and a depot only work if they are **active**: part
of a fief, a player's capital, or **held by an army**. Otherwise they are
**inert**.

A **ruin** produces nothing; a ruined castle gives no defense, even as a fief
capital. Infrastructure is **built** in winter and **pillaged**.

---
kind: slide
id: pillage
title: Pillaging
why: "Pillage earns {{pillage_bonus}} R and wrecks the enemy's production; a pillaged castle falls to ruin, so garrison yours."
cites: [rules-pillage]
concepts: [pillage]
tracks: [diplomacy, fief, veteran]
check:
  question: "What becomes of a pillaged castle?"
  options:
    - "It loses a level."
    - "It falls into ruin."
    - "It disappears."
  answer: 1
  explain: "A pillaged castle falls into ruin; a village loses a level, so does a mill (and it disappears at level 1), a depot disappears."
---

```text
P BEA
```

Pillaging degrades the territory's infrastructure and yields **{{pillage_bonus}} R**,
plus its stock. With nothing left to pillage, the order is invalid.

| Pillaged | Effect |
|---|---|
| Castle | ruin |
| Village | −1 level |
| Mill | −1 level, it disappears at level 1 |
| Fortified village | wall falls |
| Depot | disappears |
