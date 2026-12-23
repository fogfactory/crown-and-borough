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
cites: [rules-essentials, rules-victory]
concepts: [influence, fief]
image: "/rules/{lang}/overview.webp"
image_alt: The map and the command post in spring
---

Armies do not win the game: **titles** do.

- Every **fief** you lead is worth **1 influence point**.
- The **crown** is worth 1 point, and so is the **papacy**.

Territories, armies and gold are there to **found** fiefs and **hold** them.

---
kind: slide
id: what-counts
title: What earns points and what does not
cites: [rules-victory]
concepts: [influence, influence-marriage, hostage]
image: "/codex/{lang}/what-counts.svg"
image_alt: A fief, the crown and the papacy earn a point; armies, gold and territories earn none
check:
  question: "Your house holds the largest army on the map and a lot of gold. Does that earn points?"
  options:
    - "Yes, one point per army."
    - "Only the gold."
    - "No: only titles count."
  answer: 2
  explain: "Armies, gold, territories, dignities, bishoprics and cardinalates earn nothing. Only titles count, with influence marriages, hostages and the head alliance."
---

Your influence score counts your **titles**. Three other sources are added to
it, covered later: **influence marriages**, **hostages** and the **head
alliance**.

---
kind: slide
id: objective-and-end
title: The goal and the end of the game
cites: [rules-victory]
concepts: [influence, head-alliance]
image: "/rules/{lang}/scores.webp"
image_alt: The scores panel and everyone's goal
---

The goal depends on the **number of players** and is shown in the scores
panel: a **solo** goal, and a higher one for a **head alliance** (two houses
united by a head marriage, who win together).

The game ends when a player or an alliance reaches it, when only one player is
left, or on the last year: the best score wins.

---
kind: slide
id: your-house
title: Your house at the start
cites: [rules-houses]
concepts: [house, noble, army]
image: "/rules/{lang}/houses.webp"
image_alt: Fiefs and occupations of four houses
---

You lead a **house**. At the start:

- a **capital**: a castle, {{starting_resources}} R of stock and an army of
  {{starting_troops}} troops;
- {{starting_nobles}} free **nobles**, who give the orders;
- {{starting_outposts}} one-troop **outposts**.

With no fief, capital or army left, a house is **eliminated**.
