---
kind: deck
id: winter-sheet
title: La feuille d'hiver
summary: Comment on écrit ses ordres d'hiver, comment on les paie et ce qu'on peut donner.
journey: winter-building
position: 1
minutes: 3
prerequisites: [seasons-and-sealing]
concepts: [winter-sheet]
---
kind: slide
id: winter-sheet
title: Des ordres directs, sans chaîne
cites: [rules-winter-sheet]
concepts: [winter-sheet]
tracks: [fief]
image: "/rules/{lang}/winter.webp"
image_alt: Quatre ordres d'hiver et leurs dépenses sur la carte
---

L'hiver, pas de mouvement ni de combat : tu remplis une **feuille d'ordres
directs**, sans chaîne. On y recrute, bâtit, fonde des fiefs, marie ses nobles.

L'interface propose des aides pour la plupart des ordres, mais tu peux aussi les
écrire à la main.

---
kind: slide
id: paying
title: Payer, et ne bâtir que chez soi
why: "Un ordre que vous ne pouvez pas payer en entier est refusé sans rien prélever : vérifiez les stocks de la grille qui atteint le territoire."
cites: [rules-winter-sheet]
concepts: [winter-sheet, supply-grid]
tracks: [diplomacy, fief]
check:
  question: "Ton stock ne suffit pas à payer un ordre d'hiver. Que se passe-t-il ?"
  options:
    - "L'ordre est payé en partie."
    - "Il est payé à crédit sur l'hiver suivant."
    - "L'ordre est refusé, sans rien prélever."
  answer: 2
  explain: "Si le total disponible ne suffit pas, ou si la cible est hors de toute grille du joueur, l'ordre est refusé sans rien prélever."
---

Le coût est pris sur le **stock de la case visée**, puis sur les stocks de la
**grille de ravitaillement** qui l'atteint, du plus proche au plus lointain.

On ne bâtit que **chez soi** : le territoire doit être à toi et **non occupé**
par l'ennemi.

---
kind: slide
id: gifts-first
title: Les dons passent en premier
cites: [rules-winter-sheet]
concepts: [winter-sheet]
tracks: [veteran]
---

Un **don** de ressources à un autre joueur ne coûte que les R donnés.

Tous les dons sont payés **avant** les autres ordres, mais les R donnés
n'arrivent qu'**une fois tous les dons payés** : ils financent les dépenses de
leur destinataire, mais **ne peuvent pas être redonnés** le même hiver.
