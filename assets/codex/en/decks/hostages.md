---
kind: deck
id: hostages
title: Hostages and prisoners
summary: What happens to a captured noble and who reads their orders.
journey: houses-and-alliances
position: 2
minutes: 2
prerequisites: [noble-deck]
concepts: [hostage, noble]
---
kind: slide
id: captured-noble
title: Hostage or dungeon
why: "A hostage's orders are read by their captor, and their titles count for the captor unless they sit in the dungeon."
cites: [rules-hostages]
concepts: [hostage]
tracks: [diplomacy, fief]
check:
  question: "One of your nobles is another player's hostage and issues a chain for your army. Who reads it?"
  options:
    - "Their captor, who reads it before the resolution."
    - "Nobody: a hostage commands nothing."
    - "Only you."
  answer: 0
  explain: "A hostage can still issue a chain for their player, but their captor reads it. In the dungeon, on the other hand, nothing is commanded."
---

A captured noble is held by the player whose army took them, as a **hostage**
or in the **dungeon**. The captor chooses, and can change their mind every
winter.

- **Hostage**: they can issue a chain for their player, but their **captor reads
  it**.
- **Dungeon**: nothing is commanded; their dignities and religious titles are
  suspended.

---
kind: slide
id: hostage-orders
title: Managing your prisoners
cites: [rules-hostages]
concepts: [hostage]
tracks: [veteran]
---

A captured noble becomes a **hostage by default**. Only the **bastard** goes
straight to the dungeon.

```text
O N HUG   # hostage
P N HUG   # dungeon
```

- `O N` makes the prisoner a hostage; `P N` puts them in the dungeon.
- `H N` **hands over** a noble to another player's army: a prisoner is thus
  **returned**, or a free noble entrusted as a pledge, for a marriage for
  example.
