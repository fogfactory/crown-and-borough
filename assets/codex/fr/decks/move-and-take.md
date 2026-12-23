---
kind: deck
id: move-and-take
title: Se déplacer et tenir des territoires
summary: Lire la carte, avancer sur une case, et comprendre qui contrôle quoi.
journey: first-turn
position: 4
minutes: 5
prerequisites: [orders-chain]
concepts: [trigram, control, occupation, fief]
---
kind: slide
id: read-the-map
title: Lire la carte
cites: [rules-map]
concepts: [trigram]
---

- Un **territoire** porte le nom d'une commune et un code de trois lettres, son
  **trigramme** (`ROS`, `BOI`…), que les ordres utilisent.
- Le **terrain** se lit aux symboles de la case : herbe pour la plaine, arbres
  pour la forêt, arcs pour la colline, pics pour la montagne, roseaux pour le
  marécage. Il nourrit l'armée qui s'y trouve.
- Une **frontière en pointillé** est une frontière simple : l'attaque, le
  soutien et la manœuvre la traversent.
- Une frontière **ornée d'icônes** limite ce qui la traverse : marais dense,
  lac, montagnes.

---
kind: slide
id: advance-one-square
title: Avancer d'une case
cites: [rules-combat, rules-borders]
concepts: [trigram]
---

Une armée qui **attaque** une case voisine n'a de combat à livrer que si la
case est occupée par une autre armée. Vers une **case libre**, elle se contente
d'avancer.

```text
HUG
ROS A BOI
```

- L'armée avance d'**une case au plus par saison**.
- L'attaque ne passe que par une **frontière simple** ; seule la manœuvre
  traverse un lac.
- Une case ne porte jamais plus d'une armée.

Si la case est occupée, un combat s'engage : il fait l'objet du parcours
suivant.

---
kind: slide
id: ephemeral-control
title: Hors fief, le contrôle est éphémère
cites: [rules-control]
concepts: [control, fief]
check:
  question: "Ton armée quitte un territoire qui ne fait partie d'aucun fief. À qui appartient-il ensuite ?"
  options:
    - "À toi, tant que personne ne le prend."
    - "À personne : il redevient neutre dès que l'armée part."
    - "À l'armée la plus proche."
  answer: 1
  explain: "Hors fief, une case est à un joueur tant qu'une de ses armées y stationne, et redevient neutre dès qu'elle part."
---

Le **contrôle** d'un territoire appartient au joueur qui dirige le fief dont il
fait partie. L'**occupation** est la présence d'une armée sur la case.

**Hors fief**, une case est à toi **tant qu'une de tes armées y stationne**. Dès
qu'elle part, la case redevient neutre.

C'est la raison d'être des fiefs : ils rendent ton contrôle **durable**. Ils
sont fondés l'hiver (parcours « L'hiver, bâtir »).

---
kind: slide
id: solid-fiefs
title: Un fief est solide
cites: [rules-control]
concepts: [fief, occupation]
---

Les membres d'un fief **restent à leur propriétaire**, même occupés par une
armée ennemie.

Seule la conquête de la **capitale du fief** le fait tomber, et il y faut une
armée accompagnée d'un **noble libre**. Sans noble, l'armée occupe la capitale
sans la prendre.

Quand un fief tombe, il passe tout entier au conquérant, avec le point
d'influence qui va avec : voilà pourquoi on se bat.

---
kind: slide
id: occupied-squares
title: Ce que change l'occupation
cites: [rules-control]
concepts: [occupation]
---

Une case **occupée par l'ennemi** :

- **coupe la grille de ravitaillement** de son propriétaire ;
- n'accepte **aucun investissement d'hiver** ;
- ne verse **pas de rente** si elle est dans un fief ;
- garde ses stocks sur place, mais le propriétaire n'y a pas accès et
  l'occupant peut les consommer.

Un château, un village ou un dépôt occupé rejoint la grille de l'occupant.

Occuper la case d'un rival est donc une arme, même sans prendre son fief.
