---
kind: deck
id: found-fief
title: Founding and growing a fief
summary: How to make your control lasting and to score points through fiefs.
journey: winter-building
position: 3
minutes: 4
prerequisites: [build]
concepts: [fief, capital]
---
kind: slide
id: fief-ranks
title: The rank of a fief
cites: [rules-fiefs]
concepts: [fief, capital]
tracks: [diplomacy, fief]
---

A fief's title follows its **size**:

| Territories | Title |
|---|---|
| 3 | Barony |
| 4 | County |
| 5 | Marquisate |
| 6 or more | Duchy |

The castle of its **capital** becomes a **city**. A fief is worth **1 point**,
whatever its rank.

---
kind: slide
id: found-fief
title: Founding a fief
cites: [rules-fiefs, rules-winter-sheet]
concepts: [fief, capital]
tracks: [diplomacy, fief, veteran]
---

```text
T F HUG ROS BOI BEA
```

The noble `HUG` is the **holder**, Rosemont (ROS) the **capital**, Boisrond and
Beaufort complete the fief.

You need **3 contiguous territories** you control, outside any fief, with no
enemy army, whose capital holds a **castle**. Cost: {{costs.fief_per_territory}} R
per territory.

---
kind: slide
id: grow-fief
title: Growing and ranking up
cites: [rules-fiefs, rules-winter-sheet]
concepts: [fief]
tracks: [veteran]
---

```text
T X HUG ROS FOU
T R HUG ROS
```

- **Annex** a neighboring territory: {{costs.annex_per_territory}} R. The king's
  agreement is required if it belongs to another fief.
- **Raise** the rank, once per winter, up to duchy at most:
  {{costs.rank_per_territory}} R per territory.

---
kind: slide
id: split-fief
title: Splitting a fief
cites: [rules-fiefs]
concepts: [fief]
tracks: [veteran]
---

You can **detach** from a fief a group of at least **3 contiguous territories**,
without the original fief's capital: it forms a **new fief**, whose capital
holds a castle.

- Its title must be **strictly lower** than the original fief's.
- The original fief keeps **at least 3 territories** in one piece.
- Cost: {{costs.split_per_territory}} R per detached territory.
