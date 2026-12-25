---
kind: deck
id: crown
title: La couronne
summary: Qui peut être roi, comment on l'élit et ce que la couronne rapporte.
journey: crown-church-chance
position: 1
minutes: 4
prerequisites: [dignities]
concepts: [crown]
---
kind: slide
id: king-basics
title: Le roi et la reine
cites: [rules-crown]
concepts: [crown, bishop]
tracks: [diplomacy, fief]
---

![](/rules/icons/king.webp) Le **roi** est un homme, **non bâtard**, qui ne peut pas être pape. Il règne
**à vie**.

La couronne vaut **1 point d'influence** à sa maison, en plus de ses fiefs. Son
épouse est la **reine**.

Le roi garde ses pouvoirs s'il est otage. **Au donjon**, la reine exerce la
**régence** à sa place.

---
kind: slide
id: royal-election
title: Quand élire un roi
cites: [rules-royal-election]
concepts: [crown, bishop]
tracks: [diplomacy, veteran]
---

Une élection s'ouvre au début de l'hiver quand le trône est **vacant** et que :

- **3 nobles titrés** au moins peuvent voter ;
- le clergé peut donner l'**onction** : deux évêques, ou un cardinal ou le pape.

```text
K R HUG
```

Candidature au **tour d'appel**, avant l'hiver. Le candidat : un homme, libre ou otage, non bâtard, non excommunié, qui détient
**un fief**, ni évêque, ni cardinal, ni pape.

---
kind: slide
id: royal-vote
title: Voter et être élu
cites: [rules-royal-election]
concepts: [crown, bishop]
tracks: [fief, veteran]
check:
  question: "Un candidat a 4 voix, sans aucune voix d'évêque, de cardinal ni du pape. Est-il élu ?"
  options:
    - "Non : sans onction, personne n'est élu et le trône reste vacant."
    - "Oui : il est seul en tête avec au moins 3 voix."
    - "Oui : le deuxième candidat prend sa place."
  answer: 0
  explain: "Il faut être seul en tête, avec 3 voix au moins, dont l'onction : deux évêques, ou un cardinal ou le pape. Sans onction, le deuxième ne prend pas sa place."
---

```text
V R HUG
```

Chaque **noble titré** donne **une voix** à son joueur.

L'élu est **seul en tête**, avec **3 voix au moins**, dont l'**onction**. Il est
couronné à l'investiture, en fin d'hiver ; sa couronne ne donne ni voix ni
pouvoir avant l'**hiver suivant**.

---
kind: slide
id: royal-powers
title: Ce que rapporte la couronne
why: "La couronne rapporte 1 R par fief de la carte à chaque saison d'action, plus une garde. Un roi au cachot laisse la régence à la reine."
cites: [rules-royal-powers]
concepts: [crown]
tracks: [diplomacy, fief, veteran]
---

- **Rente royale** : 1 R par fief de la carte, chaque saison d'action ; la
  reine en touche la moitié.
- **Garde** : {{troop_cap.king_guard}} troupes de plus pour le roi,
  {{troop_cap.queen_guard}} pour la reine.
- **Ordres royaux**, gratuits, {{royal.orders_per_winter}} de chaque type au
  plus par hiver :

```text
W F HUG ROS
```

`W X` : annexion ; `W R`, `W F` : rang ou fondation gratuits ; `W G` : octroi d'un fief de la couronne.
