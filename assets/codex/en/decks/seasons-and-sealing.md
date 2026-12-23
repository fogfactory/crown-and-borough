---
kind: deck
id: seasons-and-sealing
title: Seasons and sealed orders
summary: The rhythm of a year, what happens each action season and how to seal your orders.
journey: first-turn
position: 2
minutes: 5
prerequisites: [goal-and-influence]
concepts: [season, seal]
---
kind: slide
id: four-seasons
title: Four seasons a year
cites: [rules-seasons]
concepts: [season]
---

A year has four turns:

- **spring, summer, autumn**: the **action** seasons. You move your armies and
  fight;
- **winter**: the **management** season. No movement or combat: you invest,
  draw cards, marry your nobles and hold elections.

The number of years is set when the game is created.

> **Note.** When an election is open in winter, an extra turn is inserted
> before winter to carry the candidate nobles.

---
kind: slide
id: action-season
title: An action season, step by step
cites: [rules-seasons]
concepts: [season, seal]
---

Every action season follows the same five steps:

1. players give their orders through their nobles, play their cards, then
   **seal** their orders;
2. maneuvers and combat are resolved **for everyone at the same time**;
3. control of the territories is updated;
4. income and supply are computed on the **final positions**;
5. the turn report is available at the start of the next season.

You cannot see the others' orders before the resolution, and they cannot see
yours.

---
kind: slide
id: draft-and-seal
title: Draft, seal, break the seal
cites: [rules-sealing]
concepts: [seal]
check:
  question: "You saved a draft of your orders but did not seal it. The turn is resolved. What happens to your orders?"
  options:
    - "They are played normally."
    - "They are discarded: only sealed orders are read."
    - "They are played next season."
  answer: 1
  explain: "Only sealed orders are read by the resolution. An unsealed draft is discarded, unless the host triggers the resolution: see the next slide."
---

A house's orders have three states, visible to everyone, house by house:

| State | Meaning |
|---|---|
| **Pending** | nothing is saved or sealed |
| **Drafted** | a draft is saved on the server, unchecked |
| **Sealed** | the orders are checked and will be read by the resolution |

- **Saving the draft** keeps your orders even if incomplete or invalid.
  Nothing is saved automatically.
- **Sealing** checks them: one error makes them **all** rejected. You can
  reseal over them.
- **Breaking the seal** puts sealed orders back to the draft state, as long as
  the turn is not resolved.

---
kind: slide
id: when-time-runs-out
title: If you did not seal in time
cites: [rules-sealing]
concepts: [seal]
---

If the host triggers the resolution before everyone has sealed, or the turn
deadline arrives, your draft is **sealed for you**, but only with its **valid
lines**:

- an invalid chain is discarded **entirely**;
- if nothing valid is left, or nothing was saved, your house plays **without
  orders** this turn.

What is discarded appears in your turn report, as an error, in a "Discarded
orders" block that **only you** read. Every player does see which houses had no
sealed orders ("No orders this turn").

> **Tip.** Draft early, seal as soon as you are ready, and reopen if you change
> your mind.

---
kind: slide
id: public-and-secret
title: What is public, what is secret
cites: [rules-visibility]
concepts: [report]
---

**Public**: the map, armies, stocks, infrastructure and the position of
nobles.

**Secret**: everyone's **intentions**. Others only see the outcome.

Some games of power (hostages, spies) can hand others what you believed only
you knew.

At the end of the game, the **chronicle of the realm** reveals to everyone the
combats and the orders of every turn. During the game, it only holds what is
public and the combats you took part in.
