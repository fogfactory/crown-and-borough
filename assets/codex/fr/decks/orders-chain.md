---
kind: deck
id: orders-chain
title: Nobles et chaînes d'ordres
summary: Comment un noble commande une armée avec une feuille d'ordres écrite à l'avance.
journey: first-turn
position: 3
minutes: 4
prerequisites: [seasons-and-sealing]
concepts: [chain, noble, loop]
---
kind: slide
id: one-noble-one-army
title: Un noble, une armée, une chaîne
cites: [rules-chain]
concepts: [chain, noble]
tracks: [diplomacy]
image: "/rules/{lang}/chain.webp"
image_alt: Deux chaînes en saisie et leurs tracés sur la carte
---

Chaque saison d'action, un noble ![](/rules/icons/noble.webp) envoie une **chaîne d'ordres** à
**une armée** ![](/rules/icons/army.webp), même éloignée : une ligne par ordre,
`POSITION SYMBOLE [cibles]`. L'interface ajoute son nom.

Plus de nobles, plus d'armées commandées.

---
kind: slide
id: one-line-per-season
title: Une ligne par saison
cites: [rules-chain]
concepts: [chain]
tracks: [diplomacy]
check:
  question: "Ta chaîne contient trois lignes. Combien de lignes l'armée exécute-t-elle ce printemps ?"
  options:
    - "Les trois, dans l'ordre."
    - "Une seule : la première."
    - "Aucune, il faut attendre l'été."
  answer: 1
  explain: "Une armée applique une ligne par saison d'action, dans l'ordre. Les suivantes sont jouées aux saisons suivantes."
---

```text
ROS A BOI
BOI A BEA
P BEA
```

Printemps : Rosemont (ROS) vers Boisrond (BOI). Été : vers Beaufort (BEA).
Automne : pillage.

Symboles : `A` attaque, `S` soutien, `M` manœuvre, `P` pillage, `T` transfert.

---
kind: slide
id: chain-breaks
title: Quand la chaîne casse
why: "Une seule ligne impossible abandonne toute la chaîne et l'armée ne fait que défendre : vérifiez que chaque ligne convient à l'endroit où sera l'armée."
cites: [rules-chain, rules-sealing]
concepts: [chain]
tracks: [veteran]
---

Si une ligne est impossible (l'armée n'est pas où elle devrait être), la chaîne
est **abandonnée** : l'armée reste sur place, « Sans Ordre », et se défend.

Une **erreur d'écriture** est repérée plus tôt, au moment de sceller.

---
kind: slide
id: loops
title: "Les boucles : retenter jusqu'à réussir"
why: "Une boucle réessaie sans cesse : utile pour une attaque obstinée, risquée si la cible change."
cites: [rules-loops]
concepts: [loop]
tracks: [diplomacy, veteran]
---

Une ligne entre **parenthèses** est retentée chaque saison, puis la chaîne passe
à la suite.

```text
(ROS A BOI)
BOI A BEA
```

Boisrond est retenté tant que l'attaque échoue ; la suite est jouée la saison
d'après.

---
kind: slide
id: replace-a-chain
title: Remplacer une chaîne
why: "Une nouvelle chaîne annule celle en cours : ne la réécrivez que pour changer de plan, jamais pour la répéter."
cites: [rules-chain-replace]
concepts: [chain, noble]
tracks: [veteran]
check:
  question: "Deux de tes nobles envoient chacun une chaîne à la même armée la même saison. Que se passe-t-il ?"
  options:
    - "La dernière écrite remplace l'autre."
    - "L'armée exécute les deux, l'une après l'autre."
    - "Les deux sont refusées et l'armée garde son ancienne chaîne."
  answer: 2
  explain: "Chaque noble n'émet qu'une chaîne par saison, et deux chaînes visant la même armée la même saison sont toutes deux refusées."
---

Une nouvelle chaîne **remplace aussitôt** l'ancienne.

Si **deux** chaînes visent la même armée la même saison, **les deux sont
refusées**.
