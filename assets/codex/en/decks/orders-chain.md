---
kind: deck
id: orders-chain
title: Nobles and order chains
summary: How a noble commands an army with an order sheet written in advance.
journey: first-turn
position: 3
minutes: 4
prerequisites: [seasons-and-sealing]
concepts: [chain, noble, loop]
---
kind: slide
id: one-noble-one-army
title: One noble, one army, one chain
cites: [rules-chain]
concepts: [chain, noble]
tracks: [diplomacy]
image: "/rules/{lang}/chain.webp"
image_alt: Two chains being written and their paths on the map
---

Every action season, a noble ![](/rules/icons/noble.webp) sends a **chain of orders** to **one
army** ![](/rules/icons/army.webp), even a distant one: one line per order,
`POSITION SYMBOL [targets]`. The interface adds their name.

More nobles, more armies commanded.

---
kind: slide
id: one-line-per-season
title: One line per season
cites: [rules-chain]
concepts: [chain]
tracks: [diplomacy]
check:
  question: "Your chain has three lines. How many lines does the army carry out this spring?"
  options:
    - "All three, in order."
    - "Only one: the first."
    - "None, it has to wait for summer."
  answer: 1
  explain: "An army applies one line per action season, in order. The next ones are played in the following seasons."
---

```text
ROS A BOI
BOI A BEA
P BEA
```

Spring: Rosemont (ROS) to Boisrond (BOI). Summer: on to Beaufort (BEA).
Autumn: pillage.

Symbols: `A` attack, `S` support, `M` maneuver, `P` pillage, `T` transfer.

---
kind: slide
id: chain-breaks
title: When the chain breaks
why: "One impossible line drops the whole chain and the army just defends: check each line still fits where the army will be."
cites: [rules-chain, rules-sealing]
concepts: [chain]
tracks: [veteran]
---

If a line is impossible (the army is not where it should be), the chain is
**dropped**: the army stays put, "No Orders", and defends.

A **writing mistake** is caught earlier, when you seal.

---
kind: slide
id: loops
title: "Loops: retry until it works"
why: "A loop keeps retrying: good for a stubborn attack, risky if the target changes."
cites: [rules-loops]
concepts: [loop]
tracks: [diplomacy, veteran]
---

A line in **parentheses** is retried every season, then the chain moves on.

```text
(ROS A BOI)
BOI A BEA
```

Boisrond is retried as long as the attack fails; the next line is played the
season after.

---
kind: slide
id: replace-a-chain
title: Replacing a chain
why: "A new chain cancels the running one: rewrite it only to change your plan, never to repeat it."
cites: [rules-chain-replace]
concepts: [chain, noble]
tracks: [veteran]
check:
  question: "Two of your nobles each send a chain to the same army in the same season. What happens?"
  options:
    - "The last one written replaces the other."
    - "The army carries out both, one after the other."
    - "Both are rejected and the army keeps its old chain."
  answer: 2
  explain: "Each noble issues only one chain per season, and two chains aimed at the same army in the same season are both rejected."
---

A new chain **immediately replaces** the old one.

If **two** chains aim at the same army in the same season, **both are
rejected**.
