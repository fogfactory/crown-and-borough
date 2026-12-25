---
kind: deck
id: found-fief
title: Fonder et faire grandir un fief
summary: Le moyen de rendre un contrôle durable et de marquer des points par les fiefs.
journey: winter-building
position: 3
minutes: 4
prerequisites: [build]
concepts: [fief, capital]
---
kind: slide
id: fief-ranks
title: Le rang d'un fief
why: "Le rang ne change pas votre score. Il relève votre plafond de troupes, le poids de vos nobles en mariage et ce que vous pourrez détacher."
cites: [rules-fiefs]
concepts: [fief, capital]
tracks: [diplomacy, fief]
---

Le titre d'un fief suit sa **taille** :

| Territoires | Titre |
|---|---|
| 3 | Baronnie |
| 4 | Comté |
| 5 | Marquisat |
| 6 ou plus | Duché |

Le château de sa **capitale** devient une **cité**. Un fief vaut **1 point**,
quel que soit son rang.

---
kind: slide
id: found-fief
title: Fonder un fief
why: "Seul un fief rapporte un point, et il reste à vous même occupé. Sans fief, un territoire redevient neutre dès que votre armée part."
cites: [rules-fiefs, rules-winter-sheet]
concepts: [fief, capital]
tracks: [diplomacy, fief, veteran]
---

```text
T F HUG ROS BOI BEA
```

Le noble `HUG` est **titulaire**, Rosemont (ROS) la **capitale**, Boisrond et
Beaufort complètent le fief.

Il faut **3 territoires contigus** que tu contrôles, hors de tout fief, sans armée
adverse, dont la capitale porte un **château**. Coût : {{costs.fief_per_territory}} R
par territoire.

---
kind: slide
id: grow-fief
title: Agrandir et monter en rang
why: "Annexer rapporte de la rente et du plafond de troupes pour {{costs.annex_per_territory}} R par territoire. Monter de rang relève le plafond et le poids de vos mariages."
cites: [rules-fiefs, rules-winter-sheet]
concepts: [fief]
tracks: [veteran]
---

```text
T X HUG ROS FOU
T R HUG ROS
```

- **Annexer** un territoire voisin : {{costs.annex_per_territory}} R. L'accord du
  roi est requis s'il est dans un autre fief.
- **Monter** d'un rang, une fois par hiver, pas au-delà du duché :
  {{costs.rank_per_territory}} R par territoire.

---
kind: slide
id: split-fief
title: Scinder un fief
why: "Un grand fief peut en donner un nouveau, donc un point de plus. Prévoyez un château sur la nouvelle capitale : {{costs.castle}} R."
cites: [rules-fiefs]
concepts: [fief]
tracks: [veteran]
---

On peut **détacher** d'un fief un groupe d'au moins **3 territoires contigus**,
sans la capitale du fief d'origine : il forme un **nouveau fief**, dont la
capitale porte un château.

- Son titre doit être **strictement inférieur** à celui du fief d'origine.
- Le fief d'origine garde **au moins 3 territoires** d'un seul tenant.
- Coût : {{costs.split_per_territory}} R par territoire détaché.
