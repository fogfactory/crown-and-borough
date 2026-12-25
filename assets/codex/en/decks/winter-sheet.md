---
kind: deck
id: winter-sheet
title: The winter sheet
summary: How to write your winter orders, how they are paid and what you can give.
journey: winter-building
position: 1
minutes: 3
prerequisites: [seasons-and-sealing]
concepts: [winter-sheet]
---
kind: slide
id: winter-sheet
title: Direct orders, no chain
cites: [rules-winter-sheet]
concepts: [winter-sheet]
tracks: [fief]
image: "/rules/{lang}/winter.webp"
image_alt: Four winter orders and their spending on the map
---

In winter there is no movement or combat: you fill in a **sheet of direct
orders**, with no chain. You recruit, build, found fiefs and marry your nobles.

The interface offers help for most orders, but you can also write them by hand.

---
kind: slide
id: paying
title: Paying, and building only at home
why: "An order you cannot fully pay is refused and nothing is taken: check the stocks of the grid reaching the territory."
cites: [rules-winter-sheet]
concepts: [winter-sheet, supply-grid]
tracks: [diplomacy, fief]
check:
  question: "Your stock is not enough to pay for a winter order. What happens?"
  options:
    - "The order is partly paid."
    - "It is paid on credit from next winter."
    - "The order is refused, with nothing taken."
  answer: 2
  explain: "If the total available is not enough, or the target is outside every grid of the player, the order is refused and nothing is taken."
---

The cost is taken from the **stock of the targeted territory**, then from the
stocks of the **supply grid** that reaches it, nearest first.

You only build **at home**: the territory must be yours and **not occupied** by
the enemy.

---
kind: slide
id: gifts-first
title: Gifts come first
cites: [rules-winter-sheet]
concepts: [winter-sheet]
tracks: [veteran]
---

A **gift** of resources to another player costs only the R given.

All gifts are paid **before** the other orders, but the gifted R only arrive
**once every gift is paid**: they fund their recipient's spending, but **cannot
be given again** the same winter.
