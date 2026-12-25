---
kind: deck
id: hostages
title: Otages et prisonniers
summary: Ce qui arrive à un noble capturé et qui lit ses ordres.
journey: houses-and-alliances
position: 2
minutes: 2
prerequisites: [noble-deck]
concepts: [hostage, noble]
---
kind: slide
id: captured-noble
title: Otage ou donjon
why: "Les ordres d'un otage sont lus par son geôlier, et ses titres comptent pour lui, sauf au cachot."
cites: [rules-hostages]
concepts: [hostage]
tracks: [diplomacy, fief]
check:
  question: "Un de tes nobles est otage d'un autre joueur et émet une chaîne pour ton armée. Qui la lit ?"
  options:
    - "Son geôlier, qui la lit avant la résolution."
    - "Personne : un otage ne commande rien."
    - "Toi seul."
  answer: 0
  explain: "Un otage peut toujours émettre une chaîne pour son joueur, mais son geôlier la lit. Au donjon, en revanche, rien n'est commandé."
---

Un noble capturé est détenu par le joueur dont l'armée l'a pris, comme
**otage** ou au **donjon**. Le geôlier choisit, et peut changer d'avis chaque
hiver.

- **Otage** : il peut émettre une chaîne pour son joueur, mais son
  **geôlier la lit**.
- **Donjon** : rien n'est commandé ; ses dignités et titres religieux sont
  suspendus.

---
kind: slide
id: hostage-orders
title: Gérer ses prisonniers
cites: [rules-hostages]
concepts: [hostage]
tracks: [veteran]
---

Un noble capturé devient **otage par défaut**. Seul le **bâtard** va
directement au donjon.

```text
O N HUG   # otage
P N HUG   # donjon
```

- `O N` place le prisonnier en otage ; `P N` au donjon.
- `H N` **remet** un noble à l'armée d'un autre joueur : un prisonnier est ainsi
  **rendu**, ou un noble libre confié en gage, par exemple pour un mariage.
