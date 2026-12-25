---
kind: deck
id: winter-stocks
title: Stocks et prospérité
summary: Ce que devient le stock en fin d'hiver, et comment les pertes font naître des villages.
journey: winter-building
position: 4
minutes: 3
prerequisites: [found-fief]
concepts: [prosperity]
---
kind: slide
id: stocks-melt
title: Les stocks fondent
why: "Les stocks fondent chaque hiver : dépensez-les avant (recruter, construire) plutôt que de thésauriser."
cites: [rules-winter-stocks]
concepts: [supply-grid]
tracks: [diplomacy, veteran]
---

La fin d'hiver réduit les stocks en trois temps :

1. **Rapatriement** : chaque point garde 1 R, le reste rejoint la capitale
   (si la grille les relie) ;
2. **Répartition** : la capitale redonne 1 R à la fois aux points vides ;
3. **Conservation** : chacun garde son stock divisé par {{winter_stock_divisor}},
   arrondi au supérieur.

---
kind: slide
id: prosperity
title: La prospérité
why: "Chaque tranche de {{prosperity_loss_threshold}} R perdue fait grandir un village quelque part : votre gaspillage peut enrichir un voisin."
cites: [rules-prosperity]
concepts: [prosperity]
tracks: [veteran]
---

Ce qui est perdu en hiver n'est pas gaspillé : chaque tranche de
**{{prosperity_loss_threshold}} R perdus**, sur toute la carte, fait naître ou
grandir un **village** près de l'endroit où le stock a été perdu.

---
kind: slide
id: winter-order
title: L'ordre de résolution de l'hiver
cites: [rules-winter-resolution]
concepts: [winter-sheet]
tracks: [veteran]
---

Les ordres d'hiver se résolvent dans un ordre fixe :

1. sanctions du pape, 2. ordres royaux, 3. gestion (recrutements, constructions,
fiefs), 4. enquêtes et procès déposés, 5. dissolutions de mariage,
6. mariages, 7. élections, 8. investiture, 9. fin d'hiver, puis les jugements
et les assassinats.
