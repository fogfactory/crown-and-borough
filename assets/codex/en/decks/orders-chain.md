---
kind: deck
id: orders-chain
title: Nobles and order chains
summary: How a noble commands an army with an order sheet written in advance.
journey: first-turn
position: 3
minutes: 6
prerequisites: [seasons-and-sealing]
concepts: [chain, noble, loop]
---
kind: slide
id: one-noble-one-army
title: One noble, one army, one chain
cites: [rules-chain]
concepts: [chain, noble]
---

Every action season, each free (or hostage) noble can send orders to **one
army** of your player, **even a distant one**.

These orders form a **chain**, or order sheet, written in advance: one line
per order, in the form `POSITION SYMBOL [targets]`, that is: where the army is,
what it does, toward where. The interface adds the noble's name at the top.

The more nobles you have, the more armies you can command in the same season.

---
kind: slide
id: one-line-per-season
title: One line per season
cites: [rules-chain]
concepts: [chain]
check:
  question: "Your chain has three lines. How many lines does the army carry out this spring?"
  options:
    - "All three, in order."
    - "Only one: the first."
    - "None, it has to wait for summer."
  answer: 1
  explain: "An army applies one line per action season, in order. The next ones are carried out in the following seasons."
---

The army applies **one line per season**, in order. Each line starts from the
position where the army must be at that moment.

```text
HUG
ROS A BOI
BOI A ATL
P ATL
```

| Season | If all goes well | If something fails |
|---|---|---|
| Spring | `ROS A BOI`: the army enters BOI | the attack fails or the army is dislodged: it is not in BOI |
| Summer | `BOI A ATL`: it enters ATL | invalid line, the chain is dropped |
| Autumn | `P ATL`: it pillages ATL | the army stays put, with no orders |

---
kind: slide
id: chain-breaks
title: When the chain breaks
cites: [rules-chain, rules-sealing]
concepts: [chain]
---

As soon as a line becomes **invalid** (the army is not at the expected
position), the chain is **dropped** and the army stays put, "No Orders". An
army with no orders defends normally.

Two cases to tell apart:

- **a mistake in what you write** (syntax, non-adjacent square…) is caught when
  you **seal**: your orders are rejected as a whole, with the line to fix;
- **a line that cannot be carried out** because the situation changed
  (the army was pushed back) drops the chain **during the resolution**.

When your chain breaks, send the army new orders next season.

---
kind: slide
id: loops
title: "Loops: retry until it works"
cites: [rules-loops]
concepts: [loop]
---

A line in **parentheses**, `(…)`, is **retried every season** instead of
breaking the chain, until the loop ends. The chain then moves on to the next
line.

```text
HUG
(ROS A BOI)
BOI A ATL
```

If the attack fails in spring then in summer, it is retried. It succeeds in
autumn, and `BOI A ATL` is played the following spring.

The end of the loop depends on the order: an attack ends at its first success,
a support when the supported army leaves its square, a maneuver when all its
groups are delivered.

---
kind: slide
id: replace-a-chain
title: Replacing a chain
cites: [rules-chain-replace]
concepts: [chain, noble]
check:
  question: "Two of your nobles each send a chain to the same army in the same season. What happens?"
  options:
    - "The last one written replaces the other."
    - "Both are rejected and the army keeps its old chain."
    - "The army carries out both, one after the other."
  answer: 1
  explain: "Each noble issues only one chain per season, and two chains aimed at the same army in the same season are both rejected."
---

A new chain received by an army **immediately replaces** the previous one.

Each noble issues only **one** chain per season. If **two** chains aim at the
same army in the same season, both are **rejected** and the army keeps its old
chain.

> **Remember.** Before changing an army's course, check that none of your
> other nobles is already writing to it.
