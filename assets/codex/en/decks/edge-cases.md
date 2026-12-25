---
kind: deck
id: edge-cases
title: Edge cases
summary: The pitfalls of the rules that short games do not show.
prerequisites: []
concepts: [chain, support, maneuver]
---
kind: slide
id: loop-supports
title: Looping supports
cites: [rules-orders-table]
concepts: [support, loop]
---

A **cancelled** support does **not end** the loop: it is retried the next
season.

- **Defensive** `(XXX S YYY)`: ends when the supported army **leaves** `YYY`
  (moved or dislodged).
- **Offensive**: ends when the supported attack **succeeds**, or when there is
  no army left on `YYY`.

---
kind: slide
id: retreat-ties
title: Retreat tie-breaks
cites: [rules-retreats]
concepts: [retreat, trigram]
---

On a tie within a category, the territory **nearest** one of your castles or
villages wins, then the **smallest trigram**.

A **fief or capital** castle, of any player, **blocks** a retreat; an **inert**
castle does not.

A host army must be yours and **must not have been dislodged**.

---
kind: slide
id: supply-priority
title: Who is fed first
cites: [rules-supply-details]
concepts: [famine, supply-grid]
---

A player's source reserve feeds the **nearest** armies first, then the
**smallest**.

An army the reserve cannot cover takes **just enough to feed its value `s`**,
and leaves the rest to the next ones.

With no capital, each territory pays its occupation income to the nearest
castle, otherwise the nearest village.

---
kind: slide
id: ruins
title: Ruins and capitals
cites: [rules-ruins]
concepts: [capital]
---

`C C` on a **ruined** castle rebuilds it; on any other ruin, any construction
replaces it.

The ruined castle of a **fief capital** remains the capital: the fief holds,
**undefended**, and only `C C` can be built there.

A **famished** army pillaging its territory can ruin a fief's capital castle.

---
kind: slide
id: claims-details
title: Claims in detail
cites: [rules-claims-details]
concepts: [claim, fief]
---

- An heir carries **only one** claim; a **bastard** cannot be an heir.
- They stack, by **seniority**.
- A claim on a **usurper** has no effect; on the **exiled**, it applies at their
  death.
- With no fief or no living heir, they **lapse**.

---
kind: slide
id: maneuver-edges
title: "Maneuvers: the details"
cites: [rules-maneuver]
concepts: [maneuver]
---

- A **repeated** destination adds up its troops; **a single `+`**, on the last
  one.
- Groups of **different owners** to the same empty territory **do not arrive**;
  from the same owner, they **stack**.
- **Bad weather**: a starting army hit, the order is invalid; destinations hit,
  removed.

---
kind: slide
id: own-armies
title: Your own armies and bad weather
cites: [rules-support-cut-details, rules-self-capture, rules-weather-chains]
concepts: [support, support-cut]
---

- An attack by an army of the **same player** does not cut a support, unless it
  **dislodges** the supporting army.
- An army can **attack the empty castle** of its own player to move in, without
  the castle's defense repelling it.
- **Bad weather**: a blocked move **does not break the chain**; the line waits
  for the next season.

---
kind: slide
id: rhythm
title: Pace and deadlines
cites: [rules-sealing]
concepts: [seal]
---

A turn resolves as soon as **every house has sealed**, and the host can
**force** the resolution.

With a pace, each turn has a **deadline**: a fixed time every 1 to 7 days, or a
maximum duration from 1 h to 30 days. At the deadline, sketches are **sealed for
their authors**.
