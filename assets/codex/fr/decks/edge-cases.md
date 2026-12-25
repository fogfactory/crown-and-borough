---
kind: deck
id: edge-cases
title: Cas limites
summary: Les pièges des règles que les parties courtes ne montrent pas.
prerequisites: []
concepts: [chain, support, maneuver]
---
kind: slide
id: loop-supports
title: Les soutiens en boucle
cites: [rules-orders-table]
concepts: [support, loop]
---

Un soutien **annulé** ne met **pas fin** à la boucle : il est retenté la saison
suivante.

- **Défensif** `(XXX S YYY)` : fin quand l'armée soutenue **quitte** `YYY`
  (déplacée ou délogée).
- **Offensif** : fin quand l'attaque soutenue **réussit**, ou qu'il n'y a plus
  d'armée sur `YYY`.

---
kind: slide
id: retreat-ties
title: Départages des retraites
cites: [rules-retreats]
concepts: [retreat, trigram]
---

À égalité dans une catégorie, la case la **plus proche** d'un de tes châteaux ou
villages l'emporte, puis le **trigramme le plus petit**.

Un château de **fief ou de capitale**, de n'importe quel joueur, **bloque** une
retraite ; un château **inerte** ne la bloque pas.

Une armée hôte doit être à toi et **ne pas avoir été délogée**.

---
kind: slide
id: supply-priority
title: Qui est nourri en premier
cites: [rules-supply-details]
concepts: [famine, supply-grid]
---

La réserve des sources d'un joueur nourrit d'abord les armées **les plus
proches**, puis les **plus petites**.

Une armée que la réserve ne couvre pas prend **juste de quoi nourrir sa valeur
`s`**, et laisse le reste aux suivantes.

Sans capitale, chaque territoire verse son revenu d'occupation au château le
plus proche, sinon au village le plus proche.

---
kind: slide
id: ruins
title: Ruines et capitales
cites: [rules-ruins]
concepts: [capital]
---

`C C` sur un château en **ruine** le reconstruit ; sur une autre ruine, toute
construction la remplace.

Le château en ruine d'une **capitale de fief** reste la capitale : le fief tient,
**sans défense**, et seul `C C` peut y être construit.

Une armée **affamée** qui pille sa case peut faire tomber en ruine la capitale
d'un fief.

---
kind: slide
id: claims-details
title: Les prétentions en détail
cites: [rules-claims-details]
concepts: [claim, fief]
---

- Un héritier ne porte **qu'une** prétention ; un **bâtard** ne peut pas être
  héritier.
- Elles s'empilent, par **ancienneté**.
- Une prétention sur un **usurpateur** est sans effet ; sur l'**exilé**, elle
  s'applique à sa mort.
- Sans fief ou sans héritier vivant, elles **s'éteignent**.

---
kind: slide
id: maneuver-edges
title: "Manœuvres : les détails"
cites: [rules-maneuver]
concepts: [maneuver]
---

- Une destination **répétée** additionne ses troupes ; **un seul `+`**, sur la
  dernière.
- Des groupes de **propriétaires différents** vers la même case vide **n'arrivent
  pas** ; du même propriétaire, ils **s'empilent**.
- **Mauvais temps** : armée de départ touchée, ordre invalide ; destinations
  touchées, retirées.

---
kind: slide
id: own-armies
title: Tes propres armées et le mauvais temps
cites: [rules-support-cut-details, rules-self-capture, rules-weather-chains]
concepts: [support, support-cut]
---

- Une attaque d'une armée du **même joueur** ne coupe pas un soutien, sauf si elle
  **déloge** l'armée qui soutient.
- Une armée peut **attaquer le château vide** de son propre joueur pour s'y
  installer, sans que la défense du château la repousse.
- **Mauvais temps** : un mouvement bloqué **ne casse pas la chaîne** ; la ligne
  attend la saison suivante.

---
kind: slide
id: rhythm
title: Rythme et échéances
cites: [rules-sealing]
concepts: [seal]
---

Un tour se résout dès que **toutes les maisons ont scellé**, et l'hôte peut
**forcer** la résolution.

Avec un rythme, chaque tour a une **échéance** : un horaire fixe tous les 1 à 7
jours, ou une durée maximale de 1 h à 30 jours. À l'échéance, les esquisses sont
**scellées à la place** de leurs auteurs.
