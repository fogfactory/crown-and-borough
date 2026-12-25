---
kind: deck
id: retreats
title: Les retraites
summary: Où recule une armée délogée, quand elle fusionne et quand elle est détruite.
journey: support-and-standoffs
position: 2
minutes: 3
prerequisites: [combat-support]
concepts: [retreat]
---
kind: slide
id: retreat-where
title: Où recule une armée délogée
why: "Une armée délogée sans issue est détruite et ses nobles capturés ou tués : gardez un territoire ami vide derrière votre front."
cites: [rules-retreat, rules-retreats]
concepts: [retreat]
tracks: [diplomacy, fief]
---

Une armée **délogée** recule **en entier** vers une case voisine. Tu n'écris pas
d'ordre de retraite : le choix suit cet ordre de préférence.

1. une case **vide contrôlée par toi** (membre d'un fief, ou capitale), même
   attaquée ce tour ;
2. une autre case **vide**, sans château actif, **non attaquée** ;
3. une **armée voisine à toi**, qui l'absorbe.

La case d'où vient l'attaquant est **toujours exclue**.

---
kind: slide
id: merge-or-destroyed
title: Fusion ou destruction
cites: [rules-retreat, rules-retreats]
concepts: [retreat, hostage]
tracks: [fief, veteran]
---

Fusionner avec une armée voisine à toi : on choisit d'abord une armée **non
affamée**, puis la **plus petite**. Les tailles s'additionnent, **moins une
troupe** perdue dans la fusion.

**Sans destination possible**, l'armée est **détruite**. Ses nobles sont
capturés et deviennent les **otages** de l'armée adverse qui tient la case ;
sinon, ils **meurent**.

---
kind: slide
id: retreats-collide
title: Retraites simultanées
cites: [rules-retreat, rules-retreats]
concepts: [retreat, trigram]
tracks: [diplomacy, veteran]
check:
  question: "Deux armées délogées n'ont pour seule issue que la même case vide. Elles appartiennent à deux joueurs différents. Que se passe-t-il ?"
  options:
    - "Elles fusionnent."
    - "Elles sont détruites."
    - "La plus grande reste, l'autre recule encore."
  answer: 1
  explain: "Tous les combats du tour, retraites comprises, sont résolus en même temps. Deux armées sans autre issue que la même case vide sont détruites si elles n'ont pas le même propriétaire."
---

Tous les combats du tour sont résolus **en même temps**, retraites comprises.

Deux armées délogées dont la seule issue est la **même case vide** :

- de **joueurs différents** : elles sont **détruites** ;
- du **même joueur** : la première (trigramme d'origine le plus petit) occupe la
  case, l'autre **fusionne** avec elle.
