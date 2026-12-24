---
kind: deck
id: move-and-take
title: Se déplacer et tenir des territoires
summary: Lire la carte, avancer d'une case et comprendre qui contrôle quoi.
journey: first-turn
position: 4
minutes: 6
prerequisites: [orders-chain]
concepts: [trigram, control, occupation, fief, maneuver]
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
id: maneuver-basics
title: "Manœuvrer : déplacer sans combattre"
cites: [rules-maneuver, rules-orders-table]
concepts: [maneuver]
tracks: [diplomacy]
image: /codex/maneuver.svg
image_alt: "Une armée de 6 troupes se répartit entre Boisrond (2 troupes) et Beaufort (4 troupes)"
check:
  question: "Une armée de 6 troupes reçoit `ROS M BOI/2 BEA+`. Combien de troupes vont à Beaufort ?"
  options:
    - "2 troupes"
    - "4 troupes"
    - "6 troupes"
  answer: 1
  explain: "`BOI/2` envoie 2 troupes à Boisrond ; `BEA+` envoie toutes les troupes restantes, soit 4, à Beaufort."
---

`M` déplace une armée **sans combattre**, ou la **répartit** en groupes.

```text
ROS M BOI/2 BEA+
```

- `TER` : 1 troupe · `TER/N` : N troupes · `TER+` : toutes les troupes restantes.
- Les troupes non affectées **restent** sur place.


---
kind: slide
id: maneuver-arrival
title: Nobles, chaîne et arrivée
why: "Un groupe envoyé sur un territoire tenu ou disputé retourne à son point de départ : vous perdez la saison."
cites: [rules-maneuver]
concepts: [maneuver]
tracks: [diplomacy, veteran]
---

Les groupes **partent en fin de tour** et arrivent **en même temps** :

- case vide et non disputée : le groupe s'y installe ;
- armée alliée : il la rejoint ;
- case tenue par l'ennemi, prise ou disputée : il **retourne** à son point de
  départ.

La **chaîne suit** le groupe de la dernière destination, avec les nobles non
affectés. `*NNN` envoie un noble ailleurs.

---
kind: slide
id: ephemeral-control
title: Hors fief, le contrôle est éphémère
why: "Hors fief, un territoire conquis est perdu dès que vous le quittez."
cites: [rules-control]
concepts: [control, fief]
tracks: [diplomacy, veteran]
check:
  question: "Ton armée quitte un territoire qui ne fait partie d'aucun fief et n'est pas ta capitale. À qui appartient-il ensuite ?"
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
why: "Seule la prise de la capitale d'un fief avec un noble libre le fait tomber : gardez vos capitales."
cites: [rules-control]
concepts: [fief, occupation]
tracks: [diplomacy, veteran]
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
why: "Un territoire occupé ne rapporte aucune rente et coupe votre ravitaillement : reprenez-le d'abord."
cites: [rules-control]
concepts: [occupation]
tracks: [veteran]
---

Un blason grisé ![](/rules/icons/shield-grey.webp) marque une case **occupée par l'ennemi**. Elle :

- coupe ton **ravitaillement** (voir le parcours « Nourrir ses armées ») ;
- refuse tout **investissement d'hiver** ;
- ne verse **pas de rente** ;
- garde ses stocks, que l'occupant peut consommer.

