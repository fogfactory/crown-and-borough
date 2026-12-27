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
why: "Préparez votre premier fief dès le premier hiver : c'est la source de points la plus directe."
cites: [rules-essentials, rules-victory]
concepts: [influence, fief]
tracks: [diplomacy, fief]
---

Ce ne sont pas les armées qui font gagner : ce sont les **titres**.

| | Titre | Points |
|---|---|---:|
| ![](/rules/icons/shield-fief.webp) | Chaque **fief** que tu diriges | 1 |
| ![](/rules/icons/king.webp) | La **couronne** | 1 |
| ![](/rules/icons/pope.webp) | La **papauté** | 1 |

Un fief (3 territoires contigus au moins) n'existe pas d'office : tu dois le
**fonder** pendant l'hiver. Territoires, armées et or
servent à le fonder et à le tenir.

---
kind: slide
id: what-counts
title: Ce qui rapporte, ce qui ne rapporte rien
cites: [rules-victory]
concepts: [influence, influence-marriage, hostage]
tracks: [diplomacy]
check:
  question: "Ta maison tient la plus grande armée de la carte et beaucoup d'or. Cela te rapporte-t-il des points ?"
  options:
    - "Oui, un point par armée."
    - "Seulement l'or."
    - "Non : seuls les titres comptent."
  answer: 2
  explain: "Armées, or, territoires, dignités, évêchés et cardinalats ne rapportent rien. Seuls les titres comptent, avec les mariages d'influence, les otages et l'alliance de tête."
---

| Rapporte | Ne rapporte rien |
|---|---|
| ![](/rules/icons/shield-fief.webp) fiefs, ![](/rules/icons/king.webp) couronne, ![](/rules/icons/pope.webp) papauté | ![](/rules/icons/army.webp) armées, or, territoires, dignités |

D'autres sources s'ajoutent, vues plus tard :

- le **mariage de tête**, ton mariage le mieux classé : les deux maisons
  s'allient et gagnent **ensemble** ;
- les autres mariages, dits **d'influence** : tu gagnes les titres du conjoint ;
- les **otages** : tu gagnes les titres des nobles que tu retiens captifs (hors
  donjon).

---
kind: slide
id: objective-and-end
title: L'objectif et la fin de partie
cites: [rules-victory]
concepts: [influence, head-alliance]
tracks: [diplomacy, fief]
image: "/rules/{lang}/scores.webp"
image_alt: Le panneau des scores et l'objectif de chacun
---

L'objectif dépend du **nombre de joueurs** et s'affiche dans le panneau des
scores : un objectif **solo**, et un objectif plus élevé pour une **alliance de
tête** (deux maisons unies par un mariage de tête, qui gagnent ensemble).

L'objectif n'est vérifié qu'au **début de l'hiver**, avant tout événement
d'hiver : tu peux réagir avant. La partie s'arrête si un joueur ou une alliance
l'atteint, s'il ne reste qu'un joueur, ou à la dernière année : le meilleur
score gagne.

---
kind: slide
id: your-house
title: Ta maison au départ
cites: [rules-houses]
concepts: [house, noble, army]
---

Tu diriges une **maison**. Au départ :

- ![](/rules/icons/castle-capital.webp) une **capitale** : {{starting_resources}} R (ressources) de stock et une armée de
  {{starting_troops}} troupes ;
- ![](/rules/icons/noble.webp) {{starting_nobles}} **nobles** libres, qui donnent les ordres ;
- ![](/rules/icons/army.webp) {{starting_outposts}} **avant-postes** d'une troupe.

Sans fief, capitale ni armée, la maison est **éliminée**.

