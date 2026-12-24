---
kind: deck
id: income-production
title: Revenus et production
summary: "D'où viennent les ressources : rente des fiefs, occupation, villages et moulins."
journey: feeding-armies
position: 4
minutes: 3
prerequisites: [supply-grid]
concepts: [fief, occupation]
---
kind: slide
id: seigneurial-rent
title: La rente des fiefs
why: "La rente de fief ne peut pas être interceptée, mais perdre la capitale fait perdre la rente de tout le fief : gardez-la."
cites: [rules-income]
concepts: [fief]
---

Chaque saison d'action, un territoire de **fief** rapporte
**{{seigneurial_rent}} R**, +1 R avec un village, +1 R pour la capitale du fief.

- Elle est versée **sur la capitale** du fief : on ne peut pas l'intercepter.
- Un territoire **occupé** par l'ennemi ne verse rien.
- Capitale occupée : la rente de **tout le fief** est perdue.

---
kind: slide
id: occupation-income
title: Le revenu d'occupation
why: "Occuper avec un noble vous rapporte la rente et en prive son propriétaire."
cites: [rules-income]
concepts: [occupation]
---

Un territoire **occupé** par ton armée rapporte {{seigneurial_rent}} R (+1 R
avec un village) à **ta capitale**, si un de tes **nobles** est présent sur la
case.

Il vaut aussi pour le territoire d'un fief adverse. Il ne s'ajoute pas à la
rente d'un fief du même joueur.

---
kind: slide
id: villages-and-mills
title: Villages et moulins produisent
cites: [rules-income, rules-infrastructures]
concepts: [supply-grid]
---

| | Production par saison d'action |
|---|---|
| ![](/rules/icons/village.webp) Village | {{village_production}} R par niveau, dans son stock |
| ![](/rules/icons/mill.webp) Moulin de niveau `N` | `N` R, versés au village ou château proche |

Les stocks ne bougent que pour **nourrir une armée** : transfert `T`, ou hiver.
Une armée qui occupe une case peut **consommer** le stock qui s'y trouve.
