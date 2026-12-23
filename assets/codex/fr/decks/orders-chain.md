---
kind: deck
id: orders-chain
title: Nobles et chaînes d'ordres
summary: Comment un noble commande une armée avec une feuille d'ordres écrite à l'avance.
journey: first-turn
position: 3
minutes: 6
prerequisites: [seasons-and-sealing]
concepts: [chain, noble, loop]
---
kind: slide
id: one-noble-one-army
title: Un noble, une armée, une chaîne
cites: [rules-chain]
concepts: [chain, noble]
---

Chaque saison d'action, chaque noble libre (ou otage) peut envoyer des ordres à
**une armée** de ton joueur, **même éloignée**.

Ces ordres forment une **chaîne**, ou feuille d'ordres, écrite à l'avance :
une ligne par ordre, sous la forme `POSITION SYMBOLE [cibles]`, c'est-à-dire :
où est l'armée, ce qu'elle fait, vers où. L'interface ajoute le nom du noble en
tête.

Plus tu as de nobles, plus tu peux commander d'armées dans la même saison.

---
kind: slide
id: one-line-per-season
title: Une ligne par saison
cites: [rules-chain]
concepts: [chain]
check:
  question: "Ta chaîne contient trois lignes. Combien de lignes l'armée exécute-t-elle ce printemps ?"
  options:
    - "Les trois, dans l'ordre."
    - "Une seule : la première."
    - "Aucune, il faut attendre l'été."
  answer: 1
  explain: "Une armée applique une ligne par saison d'action, dans l'ordre. Les suivantes seront exécutées aux saisons suivantes."
---

L'armée applique **une ligne par saison**, dans l'ordre. Chaque ligne part de
la position où l'armée doit se trouver à ce moment-là.

```text
HUG
ROS A BOI
BOI A ATL
P ATL
```

| Saison | Si tout se passe bien | Si quelque chose échoue |
|---|---|---|
| Printemps | `ROS A BOI` : l'armée entre en BOI | l'attaque échoue ou l'armée est délogée : elle n'est pas en BOI |
| Été | `BOI A ATL` : elle entre en ATL | ligne invalide, la chaîne est abandonnée |
| Automne | `P ATL` : elle pille ATL | l'armée reste sur place, sans ordre |

---
kind: slide
id: chain-breaks
title: Quand la chaîne casse
cites: [rules-chain, rules-sealing]
concepts: [chain]
---

Dès qu'une ligne devient **invalide** (l'armée n'est pas à la position
attendue), la chaîne est **abandonnée** et l'armée reste sur place, « Sans
Ordre ». Une armée Sans Ordre se défend normalement.

Deux cas à bien distinguer :

- **une erreur dans ce que tu écris** (syntaxe, case non adjacente…) est
  détectée au moment de **sceller** : tes ordres sont refusés en entier, avec la
  ligne à corriger ;
- **une ligne impossible à exécuter** parce que la situation a changé
  (l'armée a été repoussée) abandonne la chaîne **pendant la résolution**.

Quand ta chaîne casse, renvoie de nouveaux ordres à l'armée la saison suivante.

---
kind: slide
id: loops
title: "Les boucles : retenter jusqu'à réussir"
cites: [rules-loops]
concepts: [loop]
---

Une ligne entre **parenthèses**, `(…)`, est **retentée chaque saison** au lieu
de casser la chaîne, jusqu'à ce que la boucle prenne fin. La chaîne passe alors
à la ligne suivante.

```text
HUG
(ROS A BOI)
BOI A ATL
```

Si l'attaque échoue au printemps puis à l'été, elle est retentée. Elle réussit
à l'automne, et `BOI A ATL` est joué au printemps suivant.

La fin de la boucle dépend de l'ordre : l'attaque se termine à sa première
réussite, un soutien quand l'armée soutenue quitte sa case, une manœuvre quand
tous ses groupes sont livrés.

---
kind: slide
id: replace-a-chain
title: Remplacer une chaîne
cites: [rules-chain-replace]
concepts: [chain, noble]
check:
  question: "Deux de tes nobles envoient chacun une chaîne à la même armée la même saison. Que se passe-t-il ?"
  options:
    - "La dernière écrite remplace l'autre."
    - "Les deux sont refusées et l'armée garde son ancienne chaîne."
    - "L'armée exécute les deux, l'une après l'autre."
  answer: 1
  explain: "Chaque noble n'émet qu'une chaîne par saison, et deux chaînes visant la même armée la même saison sont toutes deux refusées."
---

Une nouvelle chaîne reçue par une armée **remplace aussitôt** la précédente.

Chaque noble n'émet qu'**une** chaîne par saison. Si **deux** chaînes visent la
même armée la même saison, les deux sont **refusées** et l'armée garde son
ancienne chaîne.

> **À retenir.** Avant de changer le cap d'une armée, vérifie qu'aucun autre de
> tes nobles ne lui écrit déjà.
