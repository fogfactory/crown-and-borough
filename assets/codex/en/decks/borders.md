---
kind: deck
id: borders
title: Borders
summary: What attack, support and maneuver can cross.
journey: support-and-standoffs
position: 3
minutes: 2
prerequisites: [combat-support]
concepts: [border]
---
kind: slide
id: border-table
title: What each border lets through
why: "A marsh or lake border stops attacks: it shields you, and it stops you too."
cites: [rules-borders]
concepts: [border]
tracks: [diplomacy, fief, veteran]
check:
  question: "Can you attack an army on the other side of a dense marsh?"
  options:
    - "Yes, like on a plain border."
    - "Yes, but only with a support."
    - "No: an attack only crosses a plain border."
  answer: 2
  explain: "A marsh lets support and maneuver through, but not attack. Only a plain border lets all three through."
---

| Border | Attack | Support | Maneuver |
|---|:-:|:-:|:-:|
| Plain (dotted) | yes | yes | yes |
| Dense marsh | no | yes | yes |
| Lake | no | no | yes |
| Mountains | no | no | no |

---
kind: slide
id: neighbors
title: Who is a "neighbor"?
cites: [rules-borders]
concepts: [border]
tracks: [veteran]
---

"Neighbor" means a territory joined for **support**: plain border or marsh. It
is also the adjacency of retreat, supply, recruitment, plague protection, mills
and fiefs. A fief extends neither across a lake nor across mountains.

Two territories that only touch at a **point** are linked by a lake (only a
maneuver crosses it) or by mountains (nothing passes).
