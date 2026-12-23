---
kind: deck
id: sacrifice
title: Sacrificing troops
summary: The bet a noble can add to an attack, and what it costs.
journey: support-and-standoffs
position: 4
minutes: 3
prerequisites: [combat-support]
concepts: [sacrifice]
---
kind: slide
id: bet-troops
title: Betting troops
cites: [rules-sacrifice]
concepts: [sacrifice]
tracks: [diplomacy, fief]
---

An army led by a **free noble** can **bet** `n` more troops on its attack, up to
the size of the army:

```text
GFO A TPR 2
```

The bet adds to the **attack's** strength, but **not** to its supports'.

---
kind: slide
id: bet-loss
title: What the bet costs
cites: [rules-sacrifice]
concepts: [sacrifice]
tracks: [diplomacy, fief, veteran]
check:
  question: "Your attack would have won even without the bet. How many troops do you lose?"
  options:
    - "None."
    - "The whole bet."
    - "Half of the bet."
  answer: 0
  explain: "If the attack wins, you only lose the troops needed to win, at most the bet: none if it would have won without it."
---

- If the attack **fails** (a tie included), the `n` troops are **lost**.
- If it **wins**, you only lose the ones **needed** to win: none if it would have
  won without the bet.
- An army reduced to **zero** disappears. Its noble is captured by the attacked
  army if it holds its square and has a noble; otherwise they die.

---
kind: slide
id: bet-example
title: A worked example
cites: [rules-sacrifice]
concepts: [sacrifice]
tracks: [veteran]
---

Grangefort attacks Terrepierre (defense **4**) with 2 troops + 1 noble = **3**.

```text
GFO A TPR 1
GFO A TPR 2
```

- Bet **1**: strength 4, a tie, the attack **fails** and the troop is lost.
- Bet **2**: strength 5, it **wins**, but loses its 2 troops, because it needed
  them: the army disappears.
