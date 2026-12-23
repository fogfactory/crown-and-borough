---
kind: deck
id: transfers
title: Transfers
summary: Sending resources to a castle, a village, a depot or an army.
journey: feeding-armies
position: 5
minutes: 2
prerequisites: [famine]
concepts: [transfer]
---
kind: slide
id: send-resources
title: Sending food
cites: [rules-orders-table, rules-transfers]
concepts: [transfer]
tracks: [diplomacy, fief]
---

```text
ROS T FOU 2
```

An army sends `N` R, taken from the **stock of its square**, to an active castle
or village, a depot, or an **army of another owner**, within {{supply_range}}
squares of its grid.

A transfer is carried out **after combats and maneuvers**; the army does nothing
else that turn. A **starving** army cannot transfer.

---
kind: slide
id: transfer-limits
title: Cap and interception
cites: [rules-transfers]
concepts: [transfer]
tracks: [veteran]
check:
  question: "A third army holds a square on a transfer's path. What happens to the R?"
  options:
    - "They arrive normally."
    - "They are dropped on the first square held by that army."
    - "They go back to the sender."
  answer: 1
  explain: "An army that is neither the sender's nor the recipient's and holds a square of the path intercepts the convoy: the R are dropped on the first square held that way."
---

- The amount is **capped** at the supply cost of an army of that size.
- **Out of range**, the order is invalid.
- A **third** army holding a square of the path **intercepts** the convoy.
- In a **loop**, an insufficient stock sends what is left and ends the order.
