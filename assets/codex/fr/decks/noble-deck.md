---
kind: deck
id: noble-deck
title: Le deck de nobles
summary: Comment on pioche, recrute et limite ses nobles.
journey: houses-and-alliances
position: 1
minutes: 3
prerequisites: [found-fief]
concepts: [noble, dignity]
---
kind: slide
id: draw-nobles
title: Piocher dans le deck commun
why: "Chaque noble vous permet de commander une armée de plus. Avec une main pleine, vous ne tirez rien."
cites: [rules-noble-deck]
concepts: [noble]
tracks: [diplomacy, fief]
---

Les nobles viennent d'un **deck commun** à tous les joueurs, qui mêle des cartes
de **noble** (un prénom, un sexe) et de **dignité**.

```text
T N
```

Tu pioches une carte, **une fois par tour**, tant que ta main n'est pas pleine.

---
kind: slide
id: recruit-noble
title: Recruter un noble
cites: [rules-noble-deck]
concepts: [noble]
tracks: [diplomacy, fief]
check:
  question: "Où peux-tu recruter le noble d'une carte ?"
  options:
    - "Sur n'importe quel territoire à toi."
    - "Sur un château ou un village à toi où se trouve une de tes armées."
    - "Seulement dans ta capitale."
  answer: 1
  explain: "`R N CCC XXX` fait apparaître le noble sur un château ou un village du joueur où se trouve une de ses armées. Il donne des ordres dès la saison suivante."
---

```text
R N HUG ROS
```

Le noble arrive **avec l'armée** présente. S'il reçoit un ordre de déplacement
la même saison, il la suit.

Il donne ses **ordres dès la saison suivante**.

---
kind: slide
id: noble-limit
title: Un nombre de nobles limité
why: "Peu de nobles, peu d'armées commandées. Un bâtard relève la limite."
cites: [rules-noble-deck]
concepts: [noble]
tracks: [veteran]
---

Une maison compte au plus **{{noble_limit}} nobles vivants**. Chaque **bâtard**
relève ce plafond de 1, jusqu'à {{noble_limit_max}}.

Les cartes de noble, de prétention et de dignité se jouent en **toute
saison** : dans la zone des ordres spéciaux au printemps, en été et en automne,
sur la feuille d'hiver l'hiver. Elles prennent effet **avant les mouvements**.
