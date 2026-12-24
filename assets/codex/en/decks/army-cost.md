---
kind: deck
id: army-cost
title: The cost of an army
summary: An army's rations, what the terrain provides and the troop cap.
journey: feeding-armies
position: 1
minutes: 3
prerequisites: [move-and-take]
concepts: [ration, troop-cap, army]
---
kind: slide
id: rations-double
title: Each troop doubles the need
why: "Splitting pays: two armies of 2 eat {{army_cost.2}} + {{army_cost.2}}, one army of 4 eats {{army_cost.4}}."
cites: [rules-army-cost]
concepts: [ration]
tracks: [diplomacy, fief]
check:
  question: "You add one troop to an army. What happens to its need for rations?"
  options:
    - "It goes up by one ration."
    - "It doubles."
    - "It does not change."
  answer: 1
  explain: "A single troop needs one ration, and each extra troop doubles the need: big armies are very expensive."
---

Supply is computed at the **end of each action season**, never in winter.

| Troops | 1 | 2 | 3 | 4 | 5 |
|---|---:|---:|---:|---:|---:|
| Rations | {{army_cost.1}} | {{army_cost.2}} | {{army_cost.3}} | {{army_cost.4}} | {{army_cost.5}} |

A big army is a trap: it costs **more than the sum of its parts**.

---
kind: slide
id: terrain-feeds
title: The terrain feeds first
why: "Where the ground feeds little, the army depends on your grid: watch the path to your stocks."
cites: [rules-supply-network]
concepts: [ration]
tracks: [fief]
---

The terrain of the territory feeds the army standing on it:

| Terrain | Rations |
|---|---:|
| Plain | {{ration_terrain.plain}} |
| Forest | {{ration_terrain.forest}} |
| Hill | {{ration_terrain.hill}} |
| Mountain | {{ration_terrain.mountain}} |
| Marsh | {{ration_terrain.swamp}} |

The rest comes from the **supply grid**.

---
kind: slide
id: troop-cap
title: A troop cap per house
why: "Founding, annexing and ranking up raise your cap. Troops above it vanish at the end of winter."
cites: [rules-troop-cap]
concepts: [troop-cap]
tracks: [diplomacy, fief]
---

The cap adds up:

- {{troop_cap.per_noble}} troops per **noble**;
- {{troop_cap.per_territory}} troops per **territory** of your fiefs or capital;
- a **bonus per fief** by rank; the guard of the king, queen and pope.

Beyond it, nothing is **recruited**. Extra troops at the start of winter
**disappear** at its end.
