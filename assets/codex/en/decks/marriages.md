---
kind: deck
id: marriages
title: Marriages and alliances
summary: How you marry your nobles, what a marriage weighs and what an alliance earns.
journey: houses-and-alliances
position: 3
minutes: 4
prerequisites: [hostages]
concepts: [head-alliance, influence-marriage]
---
kind: slide
id: marry-two-orders
title: One marriage, two orders
why: "Without the partner's reciprocal order the marriage is refused: agree in the chat first."
cites: [rules-marriages]
concepts: [head-alliance, bishop]
tracks: [diplomacy]
---

Two **free and single** nobles, of **different sex** and of **two different
players**, marry in winter if **each player** writes the reciprocal order:

```text
M N HUG ALI
```

The other player writes `M N ALI HUG`. **Without a reciprocal**, the marriage is
refused.

A bishop, a cardinal or the pope cannot marry.

---
kind: slide
id: marriage-weight
title: The weight of a marriage
why: "A higher-titled noble weighs more: raising a fief's rank also improves your chance of the head marriage."
cites: [rules-marriages]
concepts: [head-alliance]
tracks: [diplomacy, fief, veteran]
image: "/rules/{lang}/marriages.webp"
image_alt: Two marriages between the blue house and the red house
---

A marriage weighs that of its **weaker spouse**, plus
{{alliance.density_bonus}} for each other marriage between the same two houses.

A noble weighs their **succession rank** ({{alliance.succession_rank.first}},
{{alliance.succession_rank.second}}, then {{alliance.succession_rank.other}})
plus the rank of their **highest title**: baron {{alliance.title_rank.barony}},
count {{alliance.title_rank.county}}, marquis {{alliance.title_rank.marquisate}},
duke {{alliance.title_rank.duchy}}, king {{alliance.crown_rank}}.

---
kind: slide
id: head-or-influence
title: Head or influence marriage
why: "The head marriage wins together, and neither house can win alone. Influence marriages earn the spouse's titles."
cites: [rules-marriages, rules-victory]
concepts: [head-alliance, influence-marriage]
tracks: [diplomacy, fief, veteran]
check:
  question: "Two houses are united by two marriages of different weights. Which one forms the alliance that wins together?"
  options:
    - "The oldest one, whatever its weight."
    - "The one whose weaker spouse weighs the most: the head marriage."
    - "Both, together."
  answer: 1
  explain: "Marriages are ranked by weight. The best-ranked for both houses is the head marriage; the others are influence marriages."
---

Marriages are ranked by **weight**.

- The best-ranked is the **head marriage**: a complete alliance, the two scores
  **add up** for a **shared victory**; neither house can win alone.
- The others are **influence** marriages: between allies they **strengthen the
  alliance**; with another house they earn the **spouse's titles**.

---
kind: slide
id: bastard-marriage
title: Special cases of marriage
cites: [rules-marriages, rules-dignities]
concepts: [head-alliance]
tracks: [veteran]
---

A **bastard's** marriage is always an influence marriage: it never becomes a head marriage. It earns the spouse's titles, but leads to no minor victory.

Marriages are concluded **before elections**: a man who is both engaged
(reciprocal order) and a candidate is married first, his **candidacy is
dropped** and the votes that backed him are lost.
