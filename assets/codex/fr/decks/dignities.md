---
kind: deck
id: dignities
title: Les dignités
summary: Les cartes qui donnent un pouvoir à un noble ou à une dame, visibles ou cachées.
journey: houses-and-alliances
position: 5
minutes: 4
prerequisites: [claims-succession]
concepts: [dignity]
---
kind: slide
id: dignity-basics
title: Qu'est-ce qu'une dignité ?
cites: [rules-dignities]
concepts: [dignity]
tracks: [diplomacy]
---

Une carte de dignité se joue sur un noble, le tien ou celui d'un autre (les
dignités de dame, sur une dame) :

```text
D N HUG ARC
```

Elle ne rapporte **aucun point d'influence** : elle vaut par ses **effets**,
permanents, ou par des **rituels** (un par noble et par hiver).

Les dignités **cachées** ne sont connues que de leur joueur, jusqu'à ce qu'une
enquête, une capture ou un procès les révèle.

---
kind: slide
id: bastard
title: Le bâtard
why: "Un bâtard relève votre limite de nobles, mais ne peut pas régner et son mariage ne peut jamais être un mariage de tête."
cites: [rules-dignities]
concepts: [dignity]
tracks: [fief]
check:
  question: "Que change un bâtard pour ta maison ?"
  options:
    - "Il relève ton plafond de nobles, mais ferme la ligne de succession."
    - "Il peut devenir roi."
    - "Son mariage forme une alliance de tête."
  answer: 0
  explain: "Le bâtard relève le plafond de nobles et ferme la ligne de succession ; il ne peut pas être roi et son mariage ne peut jamais être un mariage de tête."
---

Le **bâtard** se joue sur tout noble.

- Il **relève ton plafond** de nobles.
- Il **ferme la ligne de succession**.
- Il **ne peut pas être roi**.
- Son mariage **n'est pas une alliance**.

Capturé, il va **directement au donjon**.

---
kind: slide
id: visible-dignities
title: Les dignités de dame visibles
cites: [rules-dignities]
concepts: [dignity]
tracks: [veteran]
---

Une dame porte **une** dignité visible et une cachée au plus. **Bloquée** : pas de
mariage ; **libre** : mariage permis.

| Dignité | Mariage | Effet |
|---|---|---|
| D'Arc | Bloquée | +1 de force |
| Châtelaine | Libre | chaînes de son fief |
| Abbesse | Bloquée | chaînes de sa région |
| Herboriste | Bloquée | anti-peste, son armée mange 2 de moins |
| Astrologue | Libre | calamités à venir |

---
kind: slide
id: hidden-dignities
title: Les dignités cachées
why: "Une D'Éon, une sorcière ou une enchanteresse démasquée est aussitôt excommuniée : une dignité cachée est un pari."
cites: [rules-dignities]
concepts: [dignity]
tracks: [fief, veteran]
---

Toutes **libres** (le mariage est permis) et **cachées** :

| Dignité | Effet |
|---|---|
| D'Éon | passe pour un homme ; révèle les chaînes de sa région |
| Correspondante | otage : ordres du geôlier |
| Espionne | otage : main du geôlier |
| Empoisonneuse | +1 ration aux armées adverses de sa région |
| Sorcière | attire une calamité sur sa région |
| Enchanteresse | écarte une calamité |
