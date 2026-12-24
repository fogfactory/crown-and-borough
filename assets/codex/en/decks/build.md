---
kind: deck
id: build
title: Recruiting and building
summary: The troops and infrastructure you buy in winter, and what they are for.
journey: winter-building
position: 2
minutes: 3
prerequisites: [winter-sheet]
concepts: [winter-sheet, troop-cap]
---
kind: slide
id: recruit
title: Recruiting and disbanding
why: "You need a free noble on the spot or next to it: an army far from your nobles cannot be reinforced. Troops above the cap vanish at winter's end."
cites: [rules-winter-sheet, rules-troop-cap]
concepts: [troop-cap]
tracks: [diplomacy]
image: "/rules/{lang}/troop-cap.webp"
image_alt: The winter sheet facing an exceeded troop cap
---

```text
R T ROS
D T ROS
```

Recruiting a troop costs **{{costs.troop}} R** and needs a **free noble** of yours on the territory or next to it; disbanding one is free.

The **cap** limits recruitment. Extra troops at the start of winter disappear,
unless you raise the cap or disband them yourself.

---
kind: slide
id: infrastructure-costs
title: Mill, castle, depot
why: "A mill tops up the stock of the nearest village or castle every season: build it where your armies eat. Without a castle on its capital, no fief is possible."
cites: [rules-winter-sheet, rules-infrastructures]
concepts: [winter-sheet]
tracks: [fief]
---

| | Order | Cost |
|---|---|---|
| ![](/rules/icons/mill.webp) Mill, or upgrade | `C M XXX` | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} R |
| ![](/rules/icons/castle.webp) Castle, or fortified village | `C C XXX` | {{costs.castle}} R |
| ![](/rules/icons/depot.webp) Supply depot | `C D XXX` | {{costs.supply_depot}} R |

A new mill is built on an empty territory **next to a castle or a village**.

---
kind: slide
id: what-to-build
title: What to build?
why: "A depot lets you feed an army far from your castles. Without it, that army risks famine."
cites: [rules-infrastructures]
concepts: [supply-grid]
---

- ![](/rules/icons/mill.webp) **Mill**: produces resources every season.
- ![](/rules/icons/castle.webp) **Castle**: defends (defense bonus), serves as a
  supply point.
- ![](/rules/icons/depot.webp) **Supply depot**: extends the **grid**.

A castle or depot only works if it is **active**: part of a fief, a capital, or
held by an army.
