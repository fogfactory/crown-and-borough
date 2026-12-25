---
kind: deck
id: retreats
title: Retreats
summary: Where a dislodged army falls back, when it merges and when it is destroyed.
journey: support-and-standoffs
position: 2
minutes: 3
prerequisites: [combat-support]
concepts: [retreat]
---
kind: slide
id: retreat-where
title: Where a dislodged army falls back
why: "A dislodged army with no exit is destroyed and its nobles captured or killed: keep an empty friendly territory behind your front."
cites: [rules-retreat, rules-retreats]
concepts: [retreat]
tracks: [diplomacy, fief]
---

A **dislodged** army falls back **in full** to a neighboring territory. You write
no retreat order: the choice follows this order of preference.

1. an **empty territory controlled by you** (part of a fief, or capital), even if
   attacked this turn;
2. another **empty** territory, with no active castle, **not attacked**;
3. a **neighboring army of yours**, which absorbs it.

The territory the attacker came from is **always excluded**.

---
kind: slide
id: merge-or-destroyed
title: Merge or destruction
cites: [rules-retreat, rules-retreats]
concepts: [retreat, hostage]
tracks: [fief, veteran]
---

Merging with a neighboring army of yours: a **non-famished** army is chosen
first, then the **smallest**. Sizes add up, **minus one troop** lost in the
merge.

With **no possible destination**, the army is **destroyed**. Its nobles are
captured and become **hostages** of the enemy army holding the territory;
otherwise they **die**.

---
kind: slide
id: retreats-collide
title: Simultaneous retreats
cites: [rules-retreat, rules-retreats]
concepts: [retreat, trigram]
tracks: [diplomacy, veteran]
check:
  question: "Two dislodged armies have only the same empty territory as an exit. They belong to two different players. What happens?"
  options:
    - "They merge."
    - "They are destroyed."
    - "The larger one stays, the other falls back again."
  answer: 1
  explain: "All the combats of the turn, retreats included, are resolved at the same time. Two armies with no exit but the same empty territory are destroyed if they do not have the same owner."
---

All the combats of the turn are resolved **at the same time**, retreats
included.

Two dislodged armies whose only exit is the **same empty territory**:

- of **different players**: they are **destroyed**;
- of the **same player**: the first (smallest origin trigram) takes the territory,
  the other **merges** with it.
