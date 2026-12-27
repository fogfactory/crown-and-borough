---
kind: deck
id: goal-and-influence
title: "Winning: titles and influence"
summary: What earns points, what does not, and how a game ends.
journey: first-turn
position: 1
minutes: 3
prerequisites: []
concepts: [influence, fief, house, head-alliance]
---
kind: slide
id: win-with-titles
title: You win with titles
why: "Plan your first fief from the first winter: it is the most direct source of points."
cites: [rules-essentials, rules-victory]
concepts: [influence, fief]
tracks: [diplomacy, fief]
---

Armies do not win the game: **titles** do.

| | Title | Points |
|---|---|---:|
| ![](/rules/icons/shield-fief.webp) | Every **fief** you lead | 1 |
| ![](/rules/icons/king.webp) | The **crown** | 1 |
| ![](/rules/icons/pope.webp) | The **papacy** | 1 |

A fief (3 contiguous territories at least) does not exist by default: you must
**found** it during winter. Territories, armies and gold are
there to found it and hold it.

---
kind: slide
id: what-counts
title: What earns points and what does not
cites: [rules-victory]
concepts: [influence, influence-marriage, hostage]
tracks: [diplomacy]
check:
  question: "Your house holds the largest army on the map and a lot of gold. Does that earn points?"
  options:
    - "Yes, one point per army."
    - "Only the gold."
    - "No: only titles count."
  answer: 2
  explain: "Armies, gold, territories, dignities, bishoprics and cardinalates earn nothing. Only titles count, with influence marriages, hostages and the head alliance."
---

| Earns points | Earns nothing |
|---|---|
| ![](/rules/icons/shield-fief.webp) fiefs, ![](/rules/icons/king.webp) crown, ![](/rules/icons/pope.webp) papacy | ![](/rules/icons/army.webp) armies, gold, territories, dignities |

Other sources add to it, covered later:

- the **head marriage**, your best-ranked marriage: the two houses ally and win
  **together**;
- other marriages, called **influence** marriages: you gain the spouse's titles;
- **hostages**: you gain the titles of the nobles you hold captive (outside
  the dungeon).

---
kind: slide
id: objective-and-end
title: The goal and the end of the game
cites: [rules-victory]
concepts: [influence, head-alliance]
tracks: [diplomacy, fief]
image: "/rules/{lang}/scores.webp"
image_alt: The scores panel and everyone's goal
---

The goal depends on the **number of players** and is shown in the scores
panel: a **solo** goal, and a higher one for a **head alliance** (two houses
united by a head marriage, who win together).

The goal is checked only at the **start of winter**, before any winter event:
you can react before. The game ends if a player or an alliance reached it, if
one player is left, or on the last year: the best score wins.

---
kind: slide
id: your-house
title: Your house at the start
cites: [rules-houses]
concepts: [house, noble, army]
---

You lead a **house**. At the start:

- ![](/rules/icons/castle-capital.webp) a **capital**: {{starting_resources}} R (resources) of stock and an army of
  {{starting_troops}} troops;
- ![](/rules/icons/noble.webp) {{starting_nobles}} free **nobles**, who give the orders;
- ![](/rules/icons/army.webp) {{starting_outposts}} one-troop **outposts**.

With no fief, capital or army left, a house is **eliminated**.

