---
kind: deck
id: famine
title: La famine
summary: Ce qu'une armée mal nourrie ne peut plus faire, et comment réagir.
journey: feeding-armies
position: 3
minutes: 3
prerequisites: [supply-grid]
concepts: [famine, ration]
---
kind: slide
id: starving-army
title: Une armée affamée
cites: [rules-famine]
concepts: [famine]
tracks: [diplomacy, fief, veteran]
check:
  question: "Ton armée est affamée ce tour. Peut-elle attaquer ?"
  options:
    - "Non : elle ne peut ni attaquer, ni soutenir."
    - "Oui, avec une force réduite."
    - "Oui, mais sans noble."
  answer: 0
  explain: "Une armée affamée ne peut ni attaquer, ni soutenir, ni transférer. Elle peut recevoir un transfert."
---

Une armée qui manque de rations est **affamée** jusqu'au ravitaillement
suivant. Sa **valeur ravitaillée** `s` est la plus grande taille qu'elle aurait
pu nourrir.

- Elle se défend à la force **`s − 1`**, sans bonus de noble.
- Elle **ne peut ni attaquer, ni soutenir, ni transférer**.

---
kind: slide
id: famine-lasts
title: Quand la faim dure
why: "Deux saisons de faim de suite : pillage, puis pertes de troupes, puis l'armée disparaît avec ses nobles."
cites: [rules-famine]
concepts: [famine]
tracks: [fief, veteran]
---

Si elle a **encore faim** au ravitaillement suivant :

1. elle **pille** d'abord l'infrastructure de sa case ;
2. si cela ne suffit pas, elle **perd des troupes** jusqu'à revenir à `s` ;
3. à `s = 0`, elle **disparaît**, et ses nobles meurent avec elle.

---
kind: slide
id: react-in-time
title: Réagir à temps
cites: [rules-famine]
concepts: [famine]
tracks: [diplomacy, fief]
---

Tu as toujours **une saison complète** pour réagir :

- **rapprocher** l'armée d'une source ;
- la **diviser** : chaque groupe, plus petit, se nourrit plus facilement (les
  groupes d'une manœuvre restent affamés jusqu'au ravitaillement suivant) ;
- lui **envoyer des vivres** par un transfert `T`.
