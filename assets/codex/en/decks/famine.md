---
kind: deck
id: famine
title: Famine
summary: What a poorly fed army can no longer do, and how to react.
journey: feeding-armies
position: 3
minutes: 3
prerequisites: [supply-grid]
concepts: [famine, ration]
---
kind: slide
id: starving-army
title: A famished army
cites: [rules-famine]
concepts: [famine]
tracks: [diplomacy, fief, veteran]
check:
  question: "Your army is famished this turn. Can it attack?"
  options:
    - "No: it can neither attack nor support."
    - "Yes, with a reduced strength."
    - "Yes, but without a noble."
  answer: 0
  explain: "A famished army can neither attack, support nor transfer. It can receive a transfer."
---

An army short of rations is **famished** until the next supply. Its **supplied
value** `s` is the largest size it could have fed.

- It defends at strength **`s − 1`**, with no noble bonus.
- It **can neither attack, support nor transfer**.

---
kind: slide
id: famine-lasts
title: When hunger lasts
why: "Two hungry seasons in a row: pillage, then troop losses, then the army and its nobles are gone."
cites: [rules-famine]
concepts: [famine]
tracks: [fief, veteran]
---

If it is **still hungry** at the next supply:

1. it first **pillages** the infrastructure of its territory;
2. if that is not enough, it **loses troops** until it is back to `s`;
3. at `s = 0` it **disappears**, and its nobles die with it.

---
kind: slide
id: react-in-time
title: React in time
cites: [rules-famine]
concepts: [famine]
tracks: [diplomacy, fief]
---

You always have **a full season** to react:

- **move** the army closer to a source;
- **split** it: each smaller group is easier to feed (the groups of a maneuver
  stay famished until the next supply);
- **send it food** with a transfer `T`.
