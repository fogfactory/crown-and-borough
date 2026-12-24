---
kind: deck
id: build
title: Recruter et bâtir
summary: Les troupes et les infrastructures qu'on achète l'hiver, et à quoi elles servent.
journey: winter-building
position: 2
minutes: 3
prerequisites: [winter-sheet]
concepts: [winter-sheet, troop-cap]
---
kind: slide
id: recruit
title: Recruter et licencier
cites: [rules-winter-sheet, rules-troop-cap]
concepts: [troop-cap]
tracks: [diplomacy]
image: "/rules/{lang}/troop-cap.webp"
image_alt: La feuille d'hiver face à un plafond de troupes dépassé
---

```text
R T ROS
D T ROS
```

Recruter une troupe coûte **{{costs.troop}} R** et demande un **noble libre** à toi sur la case ou à côté ; en licencier une est gratuit.

Le **plafond** limite le recrutement. Les troupes en trop au début de l'hiver
disparaissent, sauf si tu relèves le plafond ou licencies toi-même.

---
kind: slide
id: infrastructure-costs
title: Moulin, château, dépôt
cites: [rules-winter-sheet, rules-infrastructures]
concepts: [winter-sheet]
tracks: [fief]
---

| | Ordre | Coût |
|---|---|---|
| ![](/rules/icons/mill.webp) Moulin, ou amélioration | `C M XXX` | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} R |
| ![](/rules/icons/castle.webp) Château, ou village fortifié | `C C XXX` | {{costs.castle}} R |
| ![](/rules/icons/depot.webp) Dépôt de vivres | `C D XXX` | {{costs.supply_depot}} R |

Un nouveau moulin se bâtit sur une case vide **voisine d'un château ou d'un village**.

---
kind: slide
id: what-to-build
title: Que bâtir ?
cites: [rules-infrastructures]
concepts: [supply-grid]
---

- ![](/rules/icons/mill.webp) **Moulin** : produit des ressources chaque saison.
- ![](/rules/icons/castle.webp) **Château** : défend (bonus de défense), sert de
  point de ravitaillement.
- ![](/rules/icons/depot.webp) **Dépôt de vivres** : étend la **grille**.

Un château ou un dépôt ne fonctionne que s'il est **actif** : membre d'un fief,
capitale, ou tenu par une armée.
