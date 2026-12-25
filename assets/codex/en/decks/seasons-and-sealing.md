---
kind: deck
id: seasons-and-sealing
title: Seasons and sealed orders
summary: The rhythm of a year and how to seal your orders.
journey: first-turn
position: 2
minutes: 4
prerequisites: [goal-and-influence]
concepts: [season, seal]
---
kind: slide
id: four-seasons
title: Four seasons a year
cites: [rules-seasons]
concepts: [season]
tracks: [diplomacy]
---

| Season | Type |
|---|---|
| Spring, summer, autumn | **Action**: you move and fight |
| Winter | **Management**: you build, found, marry, elect |

The number of years is set when the game is created.

---
kind: slide
id: action-season
title: An action season
cites: [rules-seasons]
concepts: [season, seal]
---

1. Orders are given, then **sealed**.
2. Everyone is resolved **at the same time**.
3. Control of the territories is updated.
4. Income and supply are computed on the **final positions**.
5. The **turn report** arrives.

You cannot see the others' orders before the resolution.

---
kind: slide
id: draft-and-seal
title: Sketch and seal
why: "One error rejects all sealed orders: seal early enough to break the seal and fix it."
cites: [rules-sealing]
concepts: [seal]
tracks: [diplomacy]
check:
  question: "All the other houses have sealed, not you: your sketch is saved. What happens?"
  options:
    - "The turn waits: it resolves when every house has sealed."
    - "The turn is resolved without you, with your sketch."
    - "The turn is resolved without you, and your orders are lost."
  answer: 0
  explain: "Only sealed orders are read. The turn waits, unless the host forces the resolution or the deadline arrives: your sketch is then sealed for you, with its valid lines."
---

| State | Meaning |
|---|---|
| **Pending** | nothing saved |
| **Sketched** | saved, not checked |
| **Sealed** | checked, read by the resolution |

**Sealing** checks the orders: one error makes them **all** rejected.
**Breaking the seal** lets you edit them, while the turn is not resolved.

---
kind: slide
id: when-time-runs-out
title: If you did not seal in time
why: "At the deadline your sketch is sealed with its valid lines only: an invalid chain is discarded whole."
cites: [rules-sealing]
concepts: [seal]
tracks: [diplomacy]
---

If the host resolves before you, or at the deadline, your sketch is **sealed for
you**, with its **valid lines** only. An invalid chain is discarded entirely.

With nothing valid, your house plays **without orders**. The report explains
what was discarded, and everyone sees who had not sealed.

---
kind: slide
id: public-and-secret
title: Public and secret
cites: [rules-visibility]
concepts: [report]
---

**Public**: the map, armies, stocks, infrastructure, the position of nobles.

**Secret**: **intentions**. Others only see the outcome.

At the end of the game, the **chronicle** reveals the orders of every turn.
