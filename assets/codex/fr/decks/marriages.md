---
kind: deck
id: marriages
title: Mariages et alliances
summary: Comment on marie ses nobles, ce que pèse un mariage et ce que rapporte une alliance.
journey: houses-and-alliances
position: 3
minutes: 4
prerequisites: [hostages]
concepts: [head-alliance, influence-marriage]
---
kind: slide
id: marry-two-orders
title: Un mariage, deux ordres
why: "Sans l'ordre réciproque du partenaire, le mariage est refusé : accordez-vous d'abord dans le chat."
cites: [rules-marriages]
concepts: [head-alliance, bishop]
tracks: [diplomacy]
---

Deux nobles **libres et célibataires**, de **sexe différent** et de **deux
joueurs différents**, se marient l'hiver si **chaque joueur** écrit l'ordre
réciproque :

```text
M N HUG ALI
```

L'autre joueur écrit `M N ALI HUG`. **Sans réciproque**, le mariage est refusé.

Un évêque, un cardinal ou le pape ne peut pas se marier.

---
kind: slide
id: marriage-weight
title: Le poids d'un mariage
why: "Un noble plus titré pèse plus : monter un fief de rang améliore aussi vos chances d'obtenir le mariage de tête."
cites: [rules-marriages]
concepts: [head-alliance]
tracks: [diplomacy, fief, veteran]
image: "/rules/{lang}/marriages.webp"
image_alt: Deux mariages entre la maison bleue et la maison rouge
---

Le poids d'un mariage est celui de l'**époux le plus faible**, plus
{{alliance.density_bonus}} par autre mariage entre les deux mêmes maisons.

Un noble pèse son **rang de succession** ({{alliance.succession_rank.first}},
{{alliance.succession_rank.second}}, puis {{alliance.succession_rank.other}})
plus le rang de son **plus haut titre** : baron {{alliance.title_rank.barony}},
comte {{alliance.title_rank.county}}, marquis {{alliance.title_rank.marquisate}},
duc {{alliance.title_rank.duchy}}, roi {{alliance.crown_rank}}.

---
kind: slide
id: head-or-influence
title: Mariage de tête ou d'influence
why: "Le mariage de tête gagne à deux, aucune maison ne peut gagner seule. Les mariages d'influence rapportent les titres du conjoint."
cites: [rules-marriages, rules-victory]
concepts: [head-alliance, influence-marriage]
tracks: [diplomacy, fief, veteran]
check:
  question: "Deux maisons sont unies par deux mariages de poids différents. Lequel forme l'alliance qui gagne ensemble ?"
  options:
    - "Le plus ancien, quel que soit son poids."
    - "Celui dont l'époux le plus faible pèse le plus : le mariage de tête."
    - "Les deux, ensemble."
  answer: 1
  explain: "Les mariages se classent par poids. Le mieux classé pour les deux maisons est le mariage de tête ; les autres sont des mariages d'influence."
---

Les mariages se classent par **poids**.

- Le mieux classé est le **mariage de tête** : alliance complète, les deux scores
  **s'additionnent** pour une **victoire commune** ; aucune des deux maisons ne
  peut gagner seule.
- Les autres sont des mariages **d'influence** : entre alliés, ils **renforcent
  l'alliance** ; avec une autre maison, ils rapportent les **titres du conjoint**.

---
kind: slide
id: bastard-marriage
title: Cas particuliers du mariage
cites: [rules-marriages, rules-dignities]
concepts: [head-alliance]
tracks: [veteran]
---

Le mariage d'un **bâtard** est toujours un mariage d'influence : il ne devient jamais un mariage de tête. Il rapporte les titres du conjoint, mais ne mène à aucune victoire mineure.

Les mariages se concluent **avant les élections** : un homme à la fois fiancé
(ordre réciproque) et candidat est marié d'abord, sa **candidature est écartée**
et les voix qui le soutenaient sont perdues.
