---
kind: deck
id: church
title: L'Église
summary: "Évêques, cardinaux et pape : leurs élections et leurs pouvoirs."
journey: crown-church-chance
position: 2
minutes: 4
prerequisites: [crown]
concepts: [bishop]
---
kind: slide
id: church-basics
title: Les évêchés
why: "Les évêques ne rapportent aucun point, mais ils votent aux élections d'évêque et deux d'entre eux peuvent oindre un roi."
cites: [rules-church]
concepts: [bishop]
tracks: [diplomacy, fief]
---

![](/rules/icons/bishop.webp) La carte est divisée en **évêchés** : les mêmes régions que les calamités.

La **papauté** vaut **1 point d'influence**. Évêques et cardinaux ne rapportent
**aucun point**, mais donnent des **voix** et des **pouvoirs**.

Un évêque, un cardinal ou le pape **ne peut pas se marier** tant qu'il garde son
titre.

---
kind: slide
id: bishop-election
title: Élire un évêque
cites: [rules-candidacies, rules-vote]
concepts: [bishop]
tracks: [fief, veteran]
---

Un évêché sans évêque ouvre une élection quand **chacun de ses villages et
châteaux** est tenu par un joueur. Les candidatures se déclarent au **tour
d'appel**, avant l'hiver.

```text
K E HUG BEU
V E HUG BEU
```

Une voix par village ou château dans l'évêché (2 pour le chef-lieu), plus 1 par
évêque, 2 par cardinal, 3 pour le pape. Le mieux placé l'emporte, **seul en
tête**.

---
kind: slide
id: cardinals
title: Les cardinaux
cites: [rules-cardinals]
concepts: [bishop]
tracks: [diplomacy, fief]
---

Un **cardinal** est un évêque promu, par une **carte** ou par une **enchère**
d'hiver :

```text
D N HUG CAR   # par une carte
N C HUG {{religion.cardinal_cost}}   # par une enchère
```

Il pèse 2 voix aux élections d'évêques, **donne l'onction** du roi à lui seul,
vote au conclave, **enquête**, **juge** (avec un autre cardinal) et peut lever la
**dîme**.

---
kind: slide
id: pope
title: Le pape
why: "Le pape peut excommunier un rival ou dissoudre un mariage qui menace votre alliance."
cites: [rules-pope, rules-vote]
concepts: [bishop]
tracks: [fief, veteran]
check:
  question: "Qui vote au conclave ?"
  options:
    - "Tous les nobles titrés."
    - "Les évêques et les cardinaux."
    - "Seulement les cardinaux, une voix chacun."
  answer: 2
  explain: "Seuls les cardinaux votent, à raison d'une voix chacun. L'élu doit obtenir plus de la moitié de tous les cardinaux."
---

Un **conclave** s'ouvre quand le trône pontifical est vide et que **2 cardinaux
au moins** sont en jeu. Les candidats sont des évêques ou des cardinaux.

Le pape vaut **1 point**, pèse 3 voix aux élections d'évêques, et peut
**excommunier** (`X E`), **dissoudre un mariage** (`X D`) et enquêter.
