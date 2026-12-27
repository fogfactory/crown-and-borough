---
kind: deck
id: dignities
title: Dignities
summary: The cards that give a noble or a lady a power, visible or hidden.
journey: houses-and-alliances
position: 5
minutes: 4
prerequisites: [claims-succession]
concepts: [dignity]
---
kind: slide
id: dignity-basics
title: What is a dignity?
cites: [rules-dignities]
concepts: [dignity]
tracks: [diplomacy]
---

A dignity card is played on a noble, yours or another's (a lady's dignities, on
a lady):

```text
D N HUG ARC
```

It earns **no influence points**: it is worth its **effects**, permanent ones,
or **rituals** (one per noble per winter).

**Hidden** dignities are known only to their player, until an investigation, a
capture or a trial reveals them.

---
kind: slide
id: bastard
title: The bastard
why: "A bastard raises your noble cap, but cannot reign and their marriage is no alliance."
cites: [rules-dignities]
concepts: [dignity]
tracks: [fief]
check:
  question: "What does a bastard change for your house?"
  options:
    - "It raises your noble cap, but closes the line of succession."
    - "They can become king."
    - "Their marriage forms a head alliance."
  answer: 0
  explain: "The bastard raises the noble cap and closes the line of succession; they cannot be king and their marriage can never be a head marriage."
---

The **bastard** can be played on any noble.

- They **raise your cap** of nobles.
- They **close the line of succession**.
- They **cannot be king**.
- Their marriage is **not an alliance**.

Captured, they go **straight to the dungeon**.

---
kind: slide
id: visible-dignities
title: Visible lady dignities
cites: [rules-dignities]
concepts: [dignity]
tracks: [veteran]
---

A lady carries **one** visible dignity and one hidden one at most. **Blocked**:
no marriage; **free**: marriage allowed.

| Dignity | Marriage | Effect |
|---|---|---|
| D'Arc | Blocked | +1 strength |
| Castellan | Free | chains of her castle owner's fiefs |
| Abbess | Blocked | chains of her region |
| Herbalist | Blocked | anti-plague, her army eats 2 less |
| Astrologer | Free | upcoming calamities |

---
kind: slide
id: hidden-dignities
title: Hidden dignities
why: "An unmasked D'Éon, Witch or Enchantress is excommunicated at once: a hidden dignity is a gamble."
cites: [rules-dignities]
concepts: [dignity]
tracks: [fief, veteran]
---

All **free** (marriage is allowed) and **hidden**:

| Dignity | Effect |
|---|---|
| D'Éon | passes as a man; reveals the chains of her region |
| Correspondent | hostage: captor's orders |
| Spy | hostage: captor's hand |
| Poisoner | +1 ration for enemy armies of her region |
| Witch | draws a calamity to her region |
| Enchantress | wards a calamity off |
