---
kind: deck
id: seasons-and-sealing
title: Saisons et ordres scellés
summary: Le rythme d'une année, ce qui se passe à chaque saison d'action et comment sceller ses ordres.
journey: first-turn
position: 2
minutes: 5
prerequisites: [goal-and-influence]
concepts: [season, seal]
---
kind: slide
id: four-seasons
title: Quatre saisons par an
cites: [rules-seasons]
concepts: [season]
---

Une année compte quatre tours :

- **printemps, été, automne** : les saisons d'**action**. On déplace ses armées
  et on combat ;
- **hiver** : la saison de **gestion**. Pas de mouvement ni de combat : on
  investit, on tire des cartes, on marie ses nobles, on tient les élections.

Le nombre d'années est fixé à la création de la partie.

> **À noter.** Quand une élection est ouverte à l'hiver, un tour s'intercale
> avant l'hiver pour porter les nobles candidats.

---
kind: slide
id: action-season
title: Une saison d'action, étape par étape
cites: [rules-seasons]
concepts: [season, seal]
---

Chaque saison d'action suit les mêmes cinq étapes :

1. les joueurs donnent leurs ordres par leurs nobles, jouent leurs cartes, puis
   **scellent** leurs ordres ;
2. manœuvres et combats sont résolus **pour tout le monde en même temps** ;
3. le contrôle des territoires est mis à jour ;
4. revenus et ravitaillement sont calculés sur les **positions finales** ;
5. le rapport de tour est disponible au début de la saison suivante.

Tu ne vois pas les ordres des autres avant la résolution, et eux ne voient pas
les tiens.

---
kind: slide
id: draft-and-seal
title: Esquisser, sceller, rompre le sceau
cites: [rules-sealing]
concepts: [seal]
check:
  question: "Tu as enregistré une esquisse d'ordres mais tu ne l'as pas scellée. Le tour est résolu. Que deviennent tes ordres ?"
  options:
    - "Ils sont joués normalement."
    - "Ils sont écartés : seuls des ordres scellés sont lus."
    - "Ils sont joués à la saison suivante."
  answer: 1
  explain: "Seuls des ordres scellés sont lus par la résolution. Une esquisse non scellée est écartée, sauf si l'hôte déclenche la résolution : voir la slide suivante."
---

Les ordres d'une maison ont trois états, visibles de tous, maison par maison :

| État | Sens |
|---|---|
| **En attente** | rien n'est enregistré ni scellé |
| **Esquissé** | une esquisse est enregistrée sur le serveur, sans vérification |
| **Scellé** | les ordres sont vérifiés et seront lus par la résolution |

- **Enregistrer l'esquisse** garde tes ordres même incomplets ou invalides.
  Rien n'est enregistré automatiquement.
- **Sceller** les vérifie : une erreur les fait refuser **en entier**. Tu peux
  resceller par-dessus.
- **Rompre le sceau** rend tes ordres scellés à l'état d'esquisse, tant que le
  tour n'est pas résolu.

---
kind: slide
id: when-time-runs-out
title: Si tu n'as pas scellé à temps
cites: [rules-sealing]
concepts: [seal]
---

Si l'hôte déclenche la résolution avant que tout le monde ait scellé, ou si
l'échéance du tour arrive, ton esquisse est **scellée à ta place**, mais
seulement avec ses **lignes valides** :

- une chaîne invalide est écartée **tout entière** ;
- si rien de valide ne reste, ou si rien n'a été enregistré, ta maison joue
  **sans ordres** ce tour-là.

Ce qui est écarté apparaît dans ton rapport de tour, en erreur, dans un bloc
« Ordres écartés » que **toi seul** lis. Tous les joueurs voient en revanche
quelles maisons n'avaient aucun ordre scellé (« Sans ordres ce tour »).

> **Conseil.** Esquisse tôt, scelle dès que tu es prêt, et rouvre si tu
> changes d'avis.

---
kind: slide
id: public-and-secret
title: Ce qui est public, ce qui est secret
cites: [rules-visibility]
concepts: [report]
---

**Public** : la carte, les armées, les stocks, les infrastructures et la
position des nobles.

**Secret** : les **intentions** de chacun. Les autres ne voient que le
résultat.

Certains jeux de pouvoir (otages, espions) peuvent livrer à d'autres ce que tu
croyais être seul à savoir.

À la fin de la partie, la **chronique du royaume** révèle à tous les combats et
les ordres de tous les tours. Pendant la partie, elle ne contient que ce qui
est public et les combats auxquels tu as pris part.
