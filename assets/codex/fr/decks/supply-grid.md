---
kind: deck
id: supply-grid
title: La grille de ravitaillement
summary: D'où vient la nourriture d'une armée, et comment la couper.
journey: feeding-armies
position: 2
minutes: 4
prerequisites: [army-cost]
concepts: [supply-grid, ration, occupation]
---
kind: slide
id: supply-points
title: Les points de ravitaillement
cites: [rules-supply-network, rules-infrastructures]
concepts: [supply-grid]
tracks: [diplomacy, fief]
---

| | Point de ravitaillement |
|---|---|
| ![](/rules/icons/castle.webp) | Château |
| ![](/rules/icons/village.webp) | Village |
| ![](/rules/icons/depot.webp) | Dépôt de vivres |
| ![](/rules/icons/castle-capital.webp) | Capitale hors fief |

Il doit être **actif** : membre d'un fief, capitale, ou tenu par une armée.
Sinon il est **inerte**.

---
kind: slide
id: grid-range
title: La grille et sa portée
cites: [rules-supply-network]
concepts: [supply-grid]
tracks: [diplomacy, fief]
image: "/rules/{lang}/territory.webp"
image_alt: Un fief dont la grille est coupée par une armée ennemie
---

La grille relie les points distants d'au plus **{{supply_range}} cases**.

Une armée à {{supply_range}} cases ou moins de l'un d'eux puise dans **tous
les stocks** de la grille, du plus proche au plus lointain. Elle mange d'abord
le stock de sa case.

---
kind: slide
id: cut-the-grid
title: Couper la grille
why: "Une armée sur le chemin de votre rival l'affame sans combat. Vérifiez vos propres routes contre le même piège."
cites: [rules-supply-network]
concepts: [supply-grid, occupation]
tracks: [diplomacy, fief, veteran]
check:
  question: "Une armée adverse se place sur le **seul** trajet entre ton armée et ton château. Que devient le ravitaillement ?"
  options:
    - "Rien ne change : la grille passe autour."
    - "L'armée adverse mange le stock du château."
    - "La liaison est coupée : le château n'est plus à portée."
  answer: 2
  explain: "Une armée adverse ou neutre coupe la liaison et arrête la portée. Un point occupé par l'ennemi sort de la grille."
---

Une armée **adverse ou neutre** sur le trajet **coupe la liaison**.

Un point **occupé par l'ennemi** sort de la grille. Un château, village ou
dépôt qu'une armée occupe en terre ennemie rejoint celle de **son occupant**.

Couper la grille d'un rival, c'est l'affamer sans le combattre.

---
kind: slide
id: foresee-famine
title: Voir venir la famine
why: "L'estimation ignore les cartes et les transferts de dernière minute : gardez une marge."
cites: [rules-supply-network]
concepts: [supply-grid]
tracks: [veteran]
---

Le résumé du trésor affiche le **risque de famine prévu**.

C'est une estimation : elle rejoue le ravitaillement de fin de tour avec tes
ordres **tels qu'ils sont rédigés**. Elle ne prévoit ni les cartes à venir, ni
un transfert ou une manœuvre de dernière minute.

Elle n'est jamais affichée en hiver.
