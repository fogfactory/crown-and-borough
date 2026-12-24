---
kind: deck
id: strongholds
title: Places fortes et pillage
summary: Les infrastructures d'une case, quand elles fonctionnent et comment on les pille.
journey: support-and-standoffs
position: 5
minutes: 3
prerequisites: [supply-grid]
concepts: [pillage, supply-grid]
---
kind: slide
id: infrastructures
title: Les infrastructures
cites: [rules-infrastructures]
concepts: [supply-grid]
tracks: [diplomacy]
---

Une case porte **une seule** infrastructure.

| | Rôle |
|---|---|
| ![](/rules/icons/castle.webp) Château | défend, point de ravitaillement ; **cité** s'il est capitale d'un fief |
| ![](/rules/icons/castle-capital.webp) Capitale | château de départ du joueur |
| ![](/rules/icons/village.webp) Village | produit des ressources par niveau |
| ![](/rules/icons/village-fortified.webp) Village fortifié | village qui défend comme un château |
| ![](/rules/icons/mill.webp) Moulin | `N` R par saison |
| ![](/rules/icons/depot.webp) Dépôt | étend la grille |

---
kind: slide
id: active-inert
title: Actif ou inerte
why: "Un château inerte ne donne ni défense ni ravitaillement : gardez-le dans un fief ou occupé."
cites: [rules-infrastructures]
concepts: [supply-grid]
tracks: [fief, veteran]
---

Un château, un village fortifié et un dépôt ne fonctionnent que s'ils sont
**actifs** : membres d'un fief, capitale d'un joueur, ou **tenus par une armée**.
Sinon ils sont **inertes**.

Une **ruine** ne produit rien ; un château en ruine n'apporte aucune défense,
même comme capitale de fief. Les infrastructures se **bâtissent** en hiver et se
**pillent**.

---
kind: slide
id: pillage
title: Piller
why: "Piller rapporte {{pillage_bonus}} R et ruine la production adverse ; un château pillé tombe en ruine : gardez le vôtre."
cites: [rules-pillage]
concepts: [pillage]
tracks: [diplomacy, fief, veteran]
check:
  question: "Que devient un château pillé ?"
  options:
    - "Il perd un niveau."
    - "Il tombe en ruine."
    - "Il disparaît."
  answer: 1
  explain: "Un château pillé tombe en ruine ; un village perd un niveau, un moulin aussi (et disparaît au niveau 1), un dépôt disparaît."
---

```text
P BEA
```

Piller dégrade l'infrastructure de la case et rapporte **{{pillage_bonus}} R**, plus
son stock. Sans infrastructure pillable, l'ordre est invalide.

| Pillée | Effet |
|---|---|
| Château | ruine |
| Village | −1 niveau |
| Moulin | −1 niveau, il disparaît au niveau 1 |
| Village fortifié | muraille tombée |
| Dépôt | disparaît |
