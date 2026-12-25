---
kind: deck
id: claims-succession
title: Prétentions et succession
summary: Comment un fief change de main à la mort de son titulaire.
journey: houses-and-alliances
position: 4
minutes: 3
prerequisites: [marriages]
concepts: [claim, succession-line, fief]
---
kind: slide
id: claims
title: Les prétentions
cites: [rules-claims]
concepts: [claim, fief, influence-marriage, head-alliance]
tracks: [fief, veteran]
---

Un noble recruté pendant un **mariage** entre l'un des tiens et un noble **fieffé
ou roi** d'un autre joueur peut **réclamer ses titres**, avec une carte
de prétention :

```text
C N HUG ALI
```

À la mort du noble visé, ses fiefs passent au **premier héritier vivant**, du
Claim le plus ancien au plus récent. Un Claim est **public**.

---
kind: slide
id: usurpation
title: Héritier ou usurpateur
why: "À la mort du titulaire, un noble libre présent sur la capitale du fief le prend et l'héritier est exilé : surveillez qui s'y trouve."
cites: [rules-claims]
concepts: [claim]
tracks: [veteran]
---

À la mort du titulaire, si la capitale du fief porte une armée avec un **noble
libre** (la garnison de l'ancien propriétaire comprise), ce noble **usurpe** le
fief, et l'héritier reçoit le titre **exilé**.

Sinon, l'héritier devient **titulaire**.

`T C HHH` renonce gratuitement à un Claim.

---
kind: slide
id: succession-line
title: La ligne de succession
cites: [rules-succession-line]
concepts: [succession-line]
tracks: [diplomacy, fief]
image: "/rules/{lang}/succession.webp"
image_alt: Les nobles d'une maison et leur rang de succession
---

La ligne de succession est l'**ordre de recrutement** de tes nobles, les bâtards
toujours en dernier.

Un noble ne reçoit un titre que si les nobles **du même sexe** placés avant lui
en ont déjà un au moins équivalent. Le clergé ne bloque personne.

Si un titulaire meurt sans héritier, son fief devient **vacant** : il reste à ta
maison, et `T A` le réattribue.
