---
kind: deck
id: move-and-take
title: Se déplacer et tenir des territoires
summary: Lire la carte, avancer d'une case et comprendre qui contrôle quoi.
journey: first-turn
position: 4
minutes: 4
prerequisites: [orders-chain]
concepts: [trigram, control, occupation, fief]
---
kind: slide
id: read-the-map
title: Lire la carte
cites: [rules-map]
concepts: [trigram]
image: "/rules/{lang}/map-reading.webp"
image_alt: Terrains et frontières de la carte
---

Chaque territoire porte un nom de commune et un **trigramme** de trois lettres,
utilisé dans les ordres. Le terrain nourrit l'armée qui s'y trouve.

Frontière en **pointillé** : tout la traverse. Frontière à **icônes** (marais
dense, lac, montagnes) : elle limite ce qui passe.

---
kind: slide
id: advance-one-square
title: Avancer d'une case
cites: [rules-combat, rules-borders]
concepts: [trigram]
---

Vers une **case libre**, une armée avance sans combattre.

```text
ROS A BOI
```

**Une case au plus par saison**, par une frontière simple. Une case occupée
déclenche un combat.

---
kind: slide
id: ephemeral-control
title: Hors fief, le contrôle est éphémère
cites: [rules-control]
concepts: [control, fief]
check:
  question: "Ton armée quitte un territoire qui ne fait partie d'aucun fief. À qui appartient-il ensuite ?"
  options:
    - "À personne : il redevient neutre dès que l'armée part."
    - "À toi, tant que personne ne le prend."
    - "À l'armée la plus proche."
  answer: 0
  explain: "Hors fief, une case est à un joueur tant qu'une de ses armées y stationne, et redevient neutre dès qu'elle part."
---

**Hors fief**, une case est à toi **tant qu'une de tes armées y stationne**.
Dès qu'elle part, elle redevient neutre.

Les **fiefs**, fondés l'hiver, rendent ton contrôle durable.

---
kind: slide
id: solid-fiefs
title: Un fief est solide
cites: [rules-control]
concepts: [fief, occupation]
---

Les cases d'un fief ![](/rules/icons/shield-fief.webp) **restent à leur propriétaire**, même
occupées.

Seule la prise de la **capitale du fief** le fait tomber, et il y faut une armée
avec un **noble libre** ![](/rules/icons/noble.webp). Il passe alors tout entier au conquérant,
point d'influence compris.

---
kind: slide
id: occupied-squares
title: Ce que change l'occupation
cites: [rules-control]
concepts: [occupation]
---

Un blason grisé ![](/rules/icons/shield-grey.webp) marque une case **occupée par l'ennemi**. Elle :

- coupe ton **ravitaillement** ;
- refuse tout **investissement d'hiver** ;
- ne verse **pas de rente** ;
- garde ses stocks, que l'occupant peut consommer.

