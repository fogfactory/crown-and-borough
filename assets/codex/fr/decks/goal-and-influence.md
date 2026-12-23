---
kind: deck
id: goal-and-influence
title: "Gagner : titres et influence"
summary: Ce qui rapporte des points, ce qui n'en rapporte pas, et comment une partie se termine.
journey: first-turn
position: 1
minutes: 3
prerequisites: []
concepts: [influence, fief, house, head-alliance]
---
kind: slide
id: win-with-titles
title: On gagne avec des titres
cites: [rules-essentials, rules-victory]
concepts: [influence, fief]
image: "/rules/{lang}/overview.webp"
image_alt: La carte et le poste de commandement au printemps
---

Ce ne sont pas les armées qui font gagner : ce sont les **titres**.

- Chaque **fief** que tu diriges vaut **1 point d'influence**.
- La **couronne** vaut 1 point, la **papauté** aussi.

Territoires, armées et or servent à **fonder** des fiefs et à **les tenir**.

---
kind: slide
id: what-counts
title: Ce qui rapporte, ce qui ne rapporte rien
cites: [rules-victory]
concepts: [influence, influence-marriage, hostage]
image: "/codex/{lang}/what-counts.svg"
image_alt: Un fief, la couronne et la papauté rapportent un point ; armées, or et territoires, aucun
check:
  question: "Ta maison tient la plus grande armée de la carte et beaucoup d'or. Cela te rapporte-t-il des points ?"
  options:
    - "Oui, un point par armée."
    - "Seulement l'or."
    - "Non : seuls les titres comptent."
  answer: 2
  explain: "Armées, or, territoires, dignités, évêchés et cardinalats ne rapportent rien. Seuls les titres comptent, avec les mariages d'influence, les otages et l'alliance de tête."
---

Ton score d'influence compte tes **titres**. Trois autres sources s'y
ajoutent, vues plus tard : les **mariages d'influence**, les **otages** et
l'**alliance de tête**.

---
kind: slide
id: objective-and-end
title: L'objectif et la fin de partie
cites: [rules-victory]
concepts: [influence, head-alliance]
image: "/rules/{lang}/scores.webp"
image_alt: Le panneau des scores et l'objectif de chacun
---

L'objectif dépend du **nombre de joueurs** et s'affiche dans le panneau des
scores : un objectif **solo**, et un objectif plus élevé pour une **alliance de
tête** (deux maisons unies par un mariage de tête, qui gagnent ensemble).

La partie s'arrête quand un joueur ou une alliance l'atteint, quand il ne
reste qu'un joueur, ou à la dernière année : le meilleur score gagne.

---
kind: slide
id: your-house
title: Ta maison au départ
cites: [rules-houses]
concepts: [house, noble, army]
image: "/rules/{lang}/houses.webp"
image_alt: Fiefs et occupations de quatre maisons
---

Tu diriges une **maison**. Au départ :

- une **capitale** : un château, {{starting_resources}} R de stock et une armée
  de {{starting_troops}} troupes ;
- {{starting_nobles}} **nobles** libres, qui donnent les ordres ;
- {{starting_outposts}} **avant-postes** d'une troupe.

Sans fief, capitale ni armée, la maison est **éliminée**.
