---
kind: deck
id: combat-support
title: Combats et soutiens
summary: Comment une saison d'action tranche les attaques, les soutiens et les défenses.
journey: support-and-standoffs
position: 1
minutes: 5
prerequisites: [orders-chain]
concepts: [chain, strength, support, support-cut, stalemate, head-on, maneuver]
balance_assumptions:
  noble_command_bonus: 1
  castle_defense_bonus: 1
  city_defense_bonus: 2
---
kind: slide
id: all-at-once
title: Tout le monde joue en même temps
cites: [rules-seasons, rules-chain]
concepts: [chain]
---

Le moteur lit **toutes les intentions ensemble**, avant de déplacer la moindre
armée : pas de premier arrivé.

Une armée sans chaîne est **Sans Ordre** : elle reste et se défend.

Pour prévoir un tour, **compare des forces**, case par case.

---
kind: slide
id: army-strength
title: La force d'une armée
cites: [rules-army-strength]
concepts: [strength]
image: /codex/army-strength.svg
image_alt: Rosemont attaque Beaufort, 2 plus 1 contre 2 plus 1 plus 1
---

Force = **taille** + **{{noble_command_bonus}}** si un noble libre est
**sur la case** + la taille de chaque armée qui la **soutient** (sans son
noble).

En **défense** seulement : **+{{castle_defense_bonus}}** château,
**+{{city_defense_bonus}}** cité.

---
kind: slide
id: who-enters
title: Qui entre sur la case ?
cites: [rules-army-strength, rules-stalemate, rules-head-on]
concepts: [strength, stalemate, head-on]
image: "/rules/{lang}/combat-tie.webp"
image_alt: Deux attaques à égalité sur une case vide
check:
  question: "Deux armées de force 3 attaquent la même case vide. Que se passe-t-il ?"
  options:
    - "La plus ancienne entre."
    - "Elles entrent et fusionnent."
    - "Aucune n'entre : c'est un statu quo."
  answer: 2
  explain: "La force doit être strictement unique au sommet entre attaquants. Une égalité bloque tout le monde, même sur une case vide."
---

**La plus forte l'emporte, si elle est seule en tête.**

- Attaquant et défenseur à égalité : la **défense** l'emporte.
- Plusieurs attaques à égalité : **aucune** n'entre.
- **Face-à-face** : la plus forte déloge l'autre ; à égalité, les deux échouent.

---
kind: slide
id: support-basics
title: Soutenir une armée
cites: [rules-orders-table, rules-support]
concepts: [support]
image: "/rules/{lang}/combat.webp"
image_alt: Une attaque soutenue contre une défense soutenue
---

`XXX S YYY` soutient la **défense** de l'armée qui reste sur `YYY`.
`XXX S YYY - ZZZ` soutient l'**attaque** de `YYY` vers `ZZZ`.

Le soutien ajoute la **taille** de l'armée qui soutient, pour n'importe quel
joueur. Une armée qui **attaque** renonce à tout soutien défensif.

---
kind: slide
id: cutting-support
title: Couper un soutien
cites: [rules-support-cut]
concepts: [support-cut]
image: /codex/cutting-support.svg
image_alt: Fougères-du-Marais soutient l'attaque de Rosemont ; une attaque de Boisrond coupe ce soutien
check:
  question: "Fougères soutient l'attaque de Rosemont vers Beaufort. L'armée de Beaufort attaque Fougères. Le soutien est-il coupé ?"
  options:
    - "Non : l'attaque vient de Beaufort, la destination du soutien."
    - "Oui, toute attaque coupe."
    - "Seulement si l'attaque réussit."
  answer: 0
  explain: "Une attaque venue de la destination du soutien offensif (ou de la case soutenue en défense) ne coupe pas. Et une attaque qui échoue coupe quand même, si elle vient d'ailleurs."
---

Un soutien est **coupé** si l'armée qui soutient est attaquée par **un autre
joueur**, **depuis une autre case** que celle soutenue.

L'attaque **n'a pas besoin de réussir**. Une armée **délogée** perd aussi son
soutien ; une armée **affamée** ne soutient pas.

---
kind: slide
id: failed-attacks-block
title: Une attaque ratée bloque quand même
cites: [rules-failed-attack, rules-head-on]
concepts: [head-on]
check:
  question: "Une attaque vers Beaufort est repoussée. Une deuxième armée, plus faible, visait aussi Beaufort. Peut-elle y entrer ?"
  options:
    - "Oui : la case est libre."
    - "Non : l'attaque repoussée bloque encore Beaufort."
    - "Oui, si elle gagne un face-à-face."
  answer: 1
  explain: "Seule exception : l'attaque qui a perdu un face-à-face ne bloque pas sa destination."
---

Une attaque **repoussée** continue d'interdire sa destination aux autres
attaquants.

**Exception** : celle qui a perdu un **face-à-face** ne bloque pas sa
destination.

---
kind: slide
id: maneuver-strength
title: Les troupes qui partent ne pèsent rien
cites: [rules-maneuver, rules-maneuver-combat]
concepts: [maneuver]
image: /rules/maneuver-example.svg
image_alt: Une manœuvre qui répartit une armée entre deux destinations
---

Une manœuvre `M` est **planifiée au début du tour** et **appliquée à la fin**.

- Les troupes qui **restent** font la force de l'armée.
- Celles qui **partent** n'ont **aucun effet** sur le combat.
- Elle n'attaque ni ne soutient.

Un groupe dont la destination est tenue, prise ou disputée **retourne à son
point de départ**.

---
kind: slide
id: worked-turn
title: Un tour de bout en bout
cites: [rules-worked-example]
concepts: [strength, support, stalemate]
image: /codex/worked-turn.svg
image_alt: Rosemont attaque Beaufort avec le soutien de Fougères-du-Marais, 4 contre 3
---

Hugues attaque Beaufort (Brune) depuis Rosemont, avec le soutien de
Fougères-du-Marais :

```text
ROS A BEA
FOU S ROS - BEA
```

Attaque : 2 troupes + 1 noble + 1 de soutien = **4**. Défense : 2 + 1 = **3**.
Hugues entre ; Brune recule vers Norgard (NOR).
