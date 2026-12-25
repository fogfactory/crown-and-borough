---
kind: deck
id: crown
title: The crown
summary: Who can be king, how they are elected and what the crown earns.
journey: crown-church-chance
position: 1
minutes: 4
prerequisites: [dignities]
concepts: [crown]
---
kind: slide
id: king-basics
title: The king and the queen
cites: [rules-crown]
concepts: [crown, bishop]
tracks: [diplomacy, fief]
---

![](/rules/icons/king.webp) The **king** is a man, **not a bastard**, who cannot be pope. He reigns **for
life**.

The crown is worth **1 influence point** to his house, on top of its fiefs. His
wife is the **queen**.

The king keeps his powers as a hostage. **In the dungeon**, the queen exercises
the **regency** in his place.

---
kind: slide
id: royal-election
title: When to elect a king
cites: [rules-royal-election]
concepts: [crown, bishop]
tracks: [diplomacy, veteran]
---

An election opens at the start of winter when the throne is **vacant** and:

- **3 titled nobles** at least can vote;
- the clergy can give the **anointing**: two bishops, or a cardinal or the pope.

```text
K R HUG
```

Candidacy on the **call turn**, before winter. The candidate: a man, free or hostage, not a bastard, not excommunicated, who
holds **a fief**, and is no bishop, cardinal or pope.

---
kind: slide
id: royal-vote
title: Voting and being elected
cites: [rules-royal-election]
concepts: [crown, bishop]
tracks: [fief, veteran]
check:
  question: "A candidate has 4 votes, none from a bishop, a cardinal or the pope. Is he elected?"
  options:
    - "No: without the anointing nobody is elected and the throne stays vacant."
    - "Yes: he is alone in the lead with at least 3 votes."
    - "Yes: the runner-up takes his place."
  answer: 0
  explain: "You must be alone in the lead, with at least 3 votes, including the anointing: two bishops, or a cardinal or the pope. Without it, the runner-up does not take his place."
---

```text
V R HUG
```

Each **titled noble** gives **one vote** to their player.

The elected is **alone in the lead**, with **at least 3 votes**, including the
**anointing**. He is crowned at the investiture, at the end of winter; his crown
gives no vote or power before the **following winter**.

---
kind: slide
id: royal-powers
title: What the crown earns
why: "The crown pays 1 R per fief on the map each action season, plus a guard. A king in the dungeon leaves the regency to the queen."
cites: [rules-royal-powers]
concepts: [crown]
tracks: [diplomacy, fief, veteran]
---

- **Royal rent**: 1 R per fief on the map, every action season; the queen takes
  half.
- **Guard**: {{troop_cap.king_guard}} extra troops for the king,
  {{troop_cap.queen_guard}} for the queen.
- **Royal orders**, free, at most {{royal.orders_per_winter}} of each type per
  winter:

```text
W F HUG ROS
```

`W X`: annexation; `W R`, `W F`: free rank or founding; `W G`: grant of a crown fief.
