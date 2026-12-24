---
kind: deck
id: noble-deck
title: The noble deck
summary: How you draw, recruit and limit your nobles.
journey: houses-and-alliances
position: 1
minutes: 3
prerequisites: [found-fief]
concepts: [noble, dignity]
---
kind: slide
id: draw-nobles
title: Drawing from the shared deck
why: "Each noble lets you command one more army. With a full hand you draw nothing."
cites: [rules-noble-deck]
concepts: [noble]
tracks: [diplomacy, fief]
---

Nobles come from a **deck shared** by all players, mixing **noble** cards (a
given name, a sex) and **dignity** cards.

```text
T N
```

You draw a card **once per turn**, as long as your hand is not full.

---
kind: slide
id: recruit-noble
title: Recruiting a noble
cites: [rules-noble-deck]
concepts: [noble]
tracks: [diplomacy, fief]
check:
  question: "Where can you recruit the noble of a card?"
  options:
    - "On any territory of yours."
    - "On a castle or village of yours where one of your armies stands."
    - "Only in your capital."
  answer: 1
  explain: "`R N CCC XXX` makes the noble appear on a castle or village of the player where one of their armies stands. They give orders from the next season."
---

```text
R N HUG ROS
```

The noble arrives **with the army** that is there. If the army receives a move
order the same season, the noble follows it.

The noble gives **orders from the next season**.

---
kind: slide
id: noble-limit
title: A limited number of nobles
why: "Few nobles means few armies commanded. A bastard raises the limit."
cites: [rules-noble-deck]
concepts: [noble]
tracks: [veteran]
---

A house has at most **{{noble_limit}} living nobles**. Each **bastard** raises
that cap by 1, up to {{noble_limit_max}}.

Noble, claim and dignity cards can be played in **any season**: in the special
orders area in spring, summer and autumn, on the winter sheet in winter. They
take effect **before movement**.
