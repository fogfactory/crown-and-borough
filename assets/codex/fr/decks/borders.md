---
kind: deck
id: borders
title: Les frontières
summary: Ce que l'attaque, le soutien et la manœuvre peuvent traverser.
journey: support-and-standoffs
position: 3
minutes: 2
prerequisites: [combat-support]
concepts: [border]
---
kind: slide
id: border-table
title: Ce que traverse chaque frontière
why: "Une frontière de marais ou de lac arrête les attaques : elle vous protège, et elle vous arrête aussi."
cites: [rules-borders]
concepts: [border]
tracks: [diplomacy, fief, veteran]
check:
  question: "Peut-on attaquer une armée de l'autre côté d'un marais dense ?"
  options:
    - "Oui, comme sur une frontière simple."
    - "Oui, mais seulement avec un soutien."
    - "Non : l'attaque ne passe que par une frontière simple."
  answer: 2
  explain: "Un marais laisse passer le soutien et la manœuvre, mais pas l'attaque. Seule la frontière simple laisse passer les trois."
---

| Frontière | Attaque | Soutien | Manœuvre |
|---|:-:|:-:|:-:|
| Simple (pointillé) | oui | oui | oui |
| Marais dense | non | oui | oui |
| Lac | non | non | oui |
| Montagnes | non | non | non |

---
kind: slide
id: neighbors
title: Qui est « voisin » ?
cites: [rules-borders]
concepts: [border]
tracks: [veteran]
---

« Voisin » désigne un territoire joint par le **soutien** : frontière simple ou
marais. C'est aussi l'adjacence de la retraite, du ravitaillement, du
recrutement, de la protection contre la peste, des moulins et des fiefs. Un
fief ne s'étend ni à travers un lac ni à travers des montagnes.

Deux territoires qui ne se touchent que par un **point** sont reliés par un lac
(seule la manœuvre le traverse) ou par des montagnes (rien ne passe).
