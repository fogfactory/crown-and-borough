---
kind: deck
id: sacrifice
title: Sacrificing troops
summary: The wager a noble can add to an attack, and what it costs.
journey: support-and-standoffs
position: 4
minutes: 3
prerequisites: [combat-support]
concepts: [sacrifice, strength]
---
kind: slide
id: bet-troops
title: Wagering troops
why: "A wager only pays when it tips a tie or a narrow loss; otherwise you lose troops for nothing."
cites: [rules-sacrifice]
concepts: [sacrifice, strength]
tracks: [diplomacy, fief]
---

An army led by a **free noble** can **wager** `n` of its troops, up to
the size of the army:

```text
GFO A TPR 2
```

The wager adds to the **attack's** strength, but **not** to its supports'.

---
kind: slide
id: bet-loss
title: What the wager costs
why: "A failed attack, a tie included, loses every wagered troop."
cites: [rules-sacrifice]
concepts: [sacrifice, strength]
tracks: [diplomacy, fief, veteran]
check:
  question: "Your attack would have won even without the wager. How many troops do you lose?"
  options:
    - "None."
    - "The whole wager."
    - "Half of the wager."
  answer: 0
  explain: "If the attack wins, you only lose the troops needed to win, at most the wager: none if it would have won without it."
---

- If the attack **fails** (a tie included), the `n` troops are **lost**.
- If it **wins**, you only lose the ones **needed** to win: none if it would have
  won without the wager.
- An army reduced to **zero** disappears. Its noble is captured by the attacked
  army if it holds its territory and has a noble; otherwise they die.

---
kind: slide
id: bet-example
title: A worked example
cites: [rules-sacrifice]
concepts: [sacrifice, strength]
tracks: [veteran]
---

Grangefort attacks Terrepierre (defense **4**) with 2 troops + 1 noble = **3**.

```text
GFO A TPR 1   # wager of 1
GFO A TPR 2   # wager of 2
```

- Wager **1**: strength 4, a tie, the attack **fails** and the troop is lost.
- Wager **2**: strength 5, it **wins**, but loses its 2 troops, because it needed
  them: the army disappears.
