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
why: "With a full hand you no longer draw: play or discard (`D C`) to keep drawing."
cites: [rules-hand]
concepts: [bonus-card]
tracks: [diplomacy, fief]
image: "/rules/{lang}/hand.webp"
image_alt: A house's hand in the order sheet
---

Your hand holds at most **{{special_orders.hand_limit}} cards**, drawn from two
shared decks: **nobles** and **events** (bonus cards and calamities).

At the end of each action season, you **draw** up to
{{special_orders.draw_orders_limit}} event cards, as long as your hand has room.

You can **give** a card to another house for an **embassy token**.

---
kind: slide
id: calamities
title: The three calamities
why: "A calamity is announced at the start of its season: play the card that cancels it in your orders that season."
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
why: "The first year suffers none; from the second, expect one and keep a counter ready."
cites: [rules-calamities]
concepts: [calamity]
tracks: [diplomacy, veteran]
---

1. **Set aside**: a drawn calamity is kept for the **next year** (the first year
   suffers none).
2. **Scheduling** in winter: a season and a region **at random**.
3. **Announcement**: at the start of each action season, the calamities of the
   season are **public**, so they can be cancelled with bonus cards.

---
kind: slide
id: weather-cards
title: Fair weather and abundant harvest
cites: [rules-bonus-cards]
concepts: [bonus-card]
tracks: [diplomacy]
---

| | Card | Effect |
|---|---|---|
| ![](/icons/sun.svg) | Fair weather `P FW XXX` | cancels bad weather, otherwise doubles production |
| ![](/icons/wheat.svg) | Abundant harvest `P AH XXX` | cancels bad harvest, otherwise doubles rations and income |

`XXX` is the region's seed village. The bonus applies **once** per region and
season.

---
kind: slide
id: revolt
title: The revolt
why: "On a famished army, a revolt can turn it neutral and kill its free nobles: feed your armies."
cites: [rules-bonus-cards]
concepts: [bonus-card]
tracks: [fief, veteran]
---

![](/icons/uprising.svg) `P RV TER` raises {{special_orders.effects.revolt_army_min_size}} to
{{special_orders.effects.revolt_army_max_size}} neutral **rebels** who attack the
occupier of the territory.

It is played on a territory whose region suffers a **bad harvest**, whose fief
or bishopric was **taxed** (this season or the last), or whose region saw a lady
**executed by trial** last season.

On a **famished army**, it can turn it neutral: its free nobles die.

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
| Tax | seigneurial or royal tax, or tithe |
| Tunnel | frees a noble, or ignores walls |
| Ambush | captures a noble of the beaten army |
| Slaughter | the attack's opponents lose troops |
| Reinforcement | adds troops to an army |
| Assassination | kills a noble, in secret |
| Justice | executes an assassination's sponsor |
