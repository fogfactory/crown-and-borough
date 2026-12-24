---
kind: deck
id: church
title: The Church
summary: "Bishops, cardinals and pope: their elections and their powers."
journey: crown-church-chance
position: 2
minutes: 4
prerequisites: [crown]
concepts: [bishop]
---
kind: slide
id: church-basics
title: The bishoprics
why: "Bishops earn no points, but they vote in bishop elections and two of them can anoint a king."
cites: [rules-church]
concepts: [bishop]
tracks: [diplomacy, fief]
---

![](/rules/icons/bishop.webp) The map is divided into **bishoprics**: the same regions as the calamities.

The **papacy** is worth **1 influence point**. Bishops and cardinals earn **no
points**, but give **votes** and **powers**.

A bishop, a cardinal or the pope **cannot marry** while holding their title.

---
kind: slide
id: bishop-election
title: Electing a bishop
cites: [rules-candidacies, rules-vote]
concepts: [bishop]
tracks: [fief, veteran]
---

A bishopric without a bishop opens an election when **each of its villages and
castles** is held by a player. Candidacies are declared on the **call turn**,
before winter.

```text
K E HUG BEU
V E HUG BEU
```

One vote per village or castle in the bishopric (2 for the seed village), plus 1
per bishop, 2 per cardinal, 3 for the pope. The best placed wins, **alone in the
lead**.

---
kind: slide
id: cardinals
title: Cardinals
cites: [rules-cardinals]
concepts: [bishop]
tracks: [diplomacy, fief]
---

A **cardinal** is a promoted bishop, through a **card** or a winter **bid**:

```text
D N HUG CAR   # with a card
N C HUG {{religion.cardinal_cost}}   # with a bid
```

They weigh 2 votes in bishop elections, **give the king's anointing** on their
own, vote at the conclave, **investigate**, **judge** (with another cardinal)
and can levy the **tithe**.

---
kind: slide
id: pope
title: The pope
why: "The pope can excommunicate a rival or dissolve a marriage that threatens your alliance."
cites: [rules-pope, rules-vote]
concepts: [bishop]
tracks: [fief, veteran]
check:
  question: "Who votes at the conclave?"
  options:
    - "All titled nobles."
    - "Bishops and cardinals."
    - "Only cardinals, one vote each."
  answer: 2
  explain: "Only cardinals vote, one vote each. The elected must get more than half of all the cardinals."
---

A **conclave** opens when the papal throne is empty and **at least 2
cardinals** are in play. Candidates are bishops or cardinals.

The pope is worth **1 point**, weighs 3 votes in bishop elections, and can
**excommunicate** (`X E`), **dissolve a marriage** (`X D`) and investigate.
