---
kind: deck
id: winter-stocks
title: Stocks and prosperity
summary: What stock becomes at the end of winter, and how losses make villages appear.
journey: winter-building
position: 4
minutes: 3
prerequisites: [found-fief]
concepts: [prosperity]
---
kind: slide
id: stocks-melt
title: Stocks melt
why: "Stocks melt every winter: spend them before (recruit, build) rather than hoard."
cites: [rules-winter-stocks]
concepts: [supply-grid]
tracks: [diplomacy, veteran]
---

The end of winter reduces stocks in three steps:

1. **Repatriation**: each point keeps 1 R, the rest joins the capital (if the
   grid links them);
2. **Distribution**: the capital gives 1 R at a time back to empty points;
3. **Conservation**: each keeps its stock divided by {{winter_stock_divisor}},
   rounded up.

---
kind: slide
id: prosperity
title: Prosperity
why: "Every {{prosperity_loss_threshold}} R lost makes a village grow somewhere: your waste can enrich a neighbor."
cites: [rules-prosperity]
concepts: [prosperity]
tracks: [veteran]
---

What is lost in winter is not wasted: every **{{prosperity_loss_threshold}} R
lost**, over the whole map, makes a **village** appear or grow near where the
stock was lost.

---
kind: slide
id: winter-order
title: The winter resolution order
cites: [rules-winter-resolution]
concepts: [winter-sheet]
tracks: [veteran]
---

Winter orders are resolved in a fixed order:

1. papal sanctions, 2. royal orders, 3. management (recruiting, building,
fiefs), 4. investigations and trials filed, 5. marriage dissolutions,
6. marriages, 7. elections, 8. investiture, 9. end of winter, then judgments and
assassinations.
