---
kind: deck
id: cards
title: Cartes et calamités
summary: La main, les calamités qui frappent les régions et les cartes qui les contrent.
journey: crown-church-chance
position: 3
minutes: 5
prerequisites: [crown]
concepts: [calamity, bonus-card]
---
kind: slide
id: hand-and-decks
title: La main et les deux decks
why: "Avec une main pleine vous ne piochez plus : jouez ou défaussez (`D C`) pour continuer à piocher."
cites: [rules-hand]
concepts: [bonus-card]
tracks: [diplomacy, fief]
image: "/rules/{lang}/hand.webp"
image_alt: La main d'une maison dans la feuille d'ordres
---

Ta main compte au plus **{{special_orders.hand_limit}} cartes**, tirées de deux
decks communs : **nobles** et **événements** (cartes bonus et calamités).

À la fin de chaque tour d'action, tu **pioches** jusqu'à
{{special_orders.draw_orders_limit}} cartes d'événements, tant que ta main a de la place.

Tu peux **donner** une carte à une autre maison contre un **jeton
d'ambassade**.

---
kind: slide
id: calamities
title: Les trois calamités
why: "Une calamité est annoncée au début de sa saison : jouez la carte qui l'annule dans vos ordres de cette saison."
cites: [rules-calamities]
concepts: [calamity]
tracks: [diplomacy, fief, veteran]
---

| | Calamité | Effet sur sa région |
|---|---|---|
| ![](/icons/reaper-scythe.svg) | Peste | armées ÷ {{special_orders.effects.plague_army_divisor}}, nobles en danger |
| ![](/icons/raining.svg) | Mauvais temps | mouvements bloqués, plus de production |
| ![](/icons/desert-skull.svg) | Mauvaise récolte | plus de rations de terrain, ni rente ni revenu d'occupation |

---
kind: slide
id: calamity-cycle
title: Le cycle d'une calamité
why: "La première année n'en subit aucune ; dès la deuxième, attendez-vous à en subir une et gardez un remède prêt."
cites: [rules-calamities]
concepts: [calamity]
tracks: [diplomacy, veteran]
---

1. **Mise de côté** : une calamité piochée est gardée pour l'**année suivante**
   (la première année n'en subit aucune).
2. **Programmation** à l'hiver : une saison et une région **au hasard**.
3. **Annonce** : au début de chaque tour d'action, les calamités de la saison
   sont **publiques**, pour qu'on puisse les annuler avec les cartes bonus.

---
kind: slide
id: weather-cards
title: Beau temps et bonne récolte
cites: [rules-bonus-cards]
concepts: [bonus-card]
tracks: [diplomacy]
---

| | Carte | Effet |
|---|---|---|
| ![](/icons/sun.svg) | Beau temps `P BT XXX` | annule le mauvais temps, sinon double la production |
| ![](/icons/wheat.svg) | Bonne récolte `P RA XXX` | annule la mauvaise récolte, sinon double rations et revenus |

`XXX` est le chef-lieu de la région. Le bonus ne s'applique qu'**une fois** par
région et par saison.

---
kind: slide
id: revolt
title: La révolte
why: "Sur une armée affamée, une révolte peut la rendre neutre et tuer ses nobles libres : nourrissez vos armées."
cites: [rules-bonus-cards]
concepts: [bonus-card]
tracks: [fief, veteran]
---

![](/icons/uprising.svg) `P RE TER` lève de {{special_orders.effects.revolt_army_min_size}} à
{{special_orders.effects.revolt_army_max_size}} **rebelles** neutres qui attaquent
l'occupant du territoire.

Elle se joue sur un territoire dont la région subit une **mauvaise récolte**, dont
le fief ou l'évêché a été **taxé** (cette saison ou la précédente), ou dont la
région a vu une dame **exécutée par procès** la saison précédente.

Sur une **armée affamée**, elle peut la rendre neutre : ses nobles libres meurent.

---
kind: slide
id: other-cards
title: Les autres cartes
cites: [rules-bonus-cards]
concepts: [bonus-card]
tracks: [veteran]
---

| Carte | Effet |
|---|---|
| Impôts | taxe seigneuriale, royale ou dîme |
| Souterrain | fait évader un noble, ou ignorer les murailles |
| Embuscade | capture un noble de l'armée vaincue |
| Boucherie | les adversaires de l'attaque perdent des troupes |
| Renfort | ajoute des troupes à une armée |
| Assassinat | tue un noble, en secret |
| Justice | exécute un commanditaire d'assassinat |
