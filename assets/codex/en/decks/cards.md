---
kind: deck
id: cards
title: Cards and calamities
summary: The hand, the calamities that strike regions and the cards that counter them.
journey: crown-church-chance
position: 3
minutes: 5
prerequisites: [crown]
concepts: [calamity, bonus-card]
---
kind: slide
id: hand-and-decks
title: The hand and the two decks
cites: [rules-hand]
concepts: [bonus-card]
tracks: [diplomacy, fief]
image: "/rules/{lang}/hand.webp"
image_alt: A house's hand in the order sheet
---

Your hand holds at most **{{special_orders.hand_limit}} cards**, drawn from two
shared decks: **nobles** and **events** (bonus cards and calamities).

At the end of each action turn, you **draw** up to
{{special_orders.draw_orders_limit}} event cards.

You can **give** a card to another house for an **embassy token**.

---
kind: slide
id: calamities
title: The three calamities
cites: [rules-calamities]
concepts: [calamity]
tracks: [diplomacy, fief, veteran]
---

| | Calamity | Effect on its region |
|---|---|---|
| ![](/icons/reaper-scythe.svg) | Plague | armies ÷ {{special_orders.effects.plague_army_divisor}}, nobles at risk |
| ![](/icons/raining.svg) | Bad weather | movement blocked, no production |
| ![](/icons/desert-skull.svg) | Bad harvest | no terrain rations, no rent or occupation income |

---
kind: slide
id: calamity-cycle
title: The cycle of a calamity
cites: [rules-calamities]
concepts: [calamity]
tracks: [veteran]
---

1. **Set aside**: a drawn calamity is kept for the **next year** (the first year
   suffers none).
2. **Scheduling** in winter: a season and a region **at random**.
3. **Announcement**: at the start of each action turn, the calamities of the
   season are **public**, so they can be cancelled with bonus cards.

---
kind: slide
id: weather-cards
title: Good weather and good harvest
cites: [rules-bonus-cards]
concepts: [bonus-card]
tracks: [diplomacy]
---

| | Card | Effect |
|---|---|---|
| ![](/icons/sun.svg) | Good weather `P BT XXX` | cancels bad weather, otherwise doubles production |
| ![](/icons/wheat.svg) | Good harvest `P RA XXX` | cancels bad harvest, otherwise doubles rations and income |

`XXX` is the region's chief place. The bonus applies **once** per region and
season.

---
kind: slide
id: revolt
title: The revolt
cites: [rules-bonus-cards]
concepts: [bonus-card]
tracks: [fief, veteran]
---

![](/icons/uprising.svg) `P RE TER` raises {{special_orders.effects.revolt_army_min_size}} to
{{special_orders.effects.revolt_army_max_size}} neutral **rebels** who attack the
occupier of the territory.

It is played on a territory whose region suffers a **bad harvest**, whose fief
or bishopric was **taxed**, or where a lady was executed.

On a **starving army**, it can turn it neutral.

---
kind: slide
id: other-cards
title: The other cards
cites: [rules-bonus-cards]
concepts: [bonus-card]
tracks: [veteran]
---

| Card | Effect |
|---|---|
| Taxes | seigneurial or royal tax, or tithe |
| Secret passage | frees a noble, or ignores walls |
| Ambush | captures a noble of the beaten army |
| Slaughter | the attack's opponents lose troops |
| Reinforcement | adds troops to an army |
| Assassination | kills a noble, in secret |
| Justice | executes an assassination's sponsor |
