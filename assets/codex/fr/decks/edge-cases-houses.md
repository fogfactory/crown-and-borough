---
kind: deck
id: edge-cases-houses
title: Cas limites des maisons et des cartes
summary: Usurpation, dignités, reine, fiefs de la couronne et cartes qui se combinent.
prerequisites: []
concepts: [claim, dignity, bonus-card]
---
kind: slide
id: usurpation-cycle
title: La durée d'une usurpation
cites: [rules-usurpation]
concepts: [claim, fief]
---

- Elle dure tant que l'**usurpateur et l'exilé vivent**.
- L'usurpateur meurt : l'**exilé** retrouve le titre, le fief revient à son
  propriétaire.
- L'exilé meurt : l'usurpateur devient **titulaire**, sauf prétention sur
  l'exilé.
- Un **troisième joueur** conquiert un fief usurpé : l'usurpateur perd tout, et
  l'exilé reste exilé.

---
kind: slide
id: bastards-and-captives
title: Bâtards et captives
cites: [rules-bastard-details]
concepts: [dignity, fief]
---

Un **bâtard** ne reçoit un nouveau fief que s'il est le **dernier** de la lignée.
Une carte de bâtard jouée sur un **héritier** annule son Claim.

Les bonus des dignités sont **suspendus au donjon**. Une **dame otage** les
garde, et son geôlier profite aussi des bonus passifs.

---
kind: slide
id: masks
title: Les identités cachées
cites: [rules-masks, rules-sorceress, rules-enchantress]
concepts: [dignity, calamity]
---

**Démasquées**, D'Éon, la Sorcière et l'Enchanteresse sont **excommuniées**
d'office.

- La **Sorcière** `D S NNN CAL` attire la première calamité du type `CAL` tirée
  cet hiver.
- L'**Enchanteresse** `D E NNN CAL` l'écarte de sa région.
- Sur la même région et le même type, la **Sorcière l'emporte**.
- Toutes deux agissent **même au donjon**.

---
kind: slide
id: queen-and-crown
title: Reine, régente et fiefs de la couronne
cites: [rules-queen, rules-crown-fief]
concepts: [crown, bishop]
---

- La **reine** garde son titre **veuve**, et le perd si elle se remarie.
  **Régente**, elle exerce les ordres royaux et la taxe royale.
- Un fief dont le joueur n'a **plus aucun noble** passe à la **couronne**, s'il y
  a un roi. Seul `W G` l'octroie.
- Un noble **marié** ne peut devenir ni évêque ni pape ; il **peut** devenir roi.
- Une enquête sur un mort coûte le prix du titre qu'il portait.

---
kind: slide
id: cards-stack
title: Quand les cartes se combinent
cites: [rules-card-details]
concepts: [bonus-card, bishop]
---

- Deux cartes **identiques** sur la même région : la première annule la
  calamité, la seconde applique le bonus ; les suivantes sont **perdues**.
- Deux **taxes** sur un fief ne se cumulent pas ; celle du **seigneur** passe avant
  la royale.
- **Dîmes** concurrentes : l'évêque, puis les cardinaux (qui se partagent la
  production), puis le pape.
- Une Bonne récolte qui annule la mauvaise récolte **annule les révoltes** en attente.

---
kind: slide
id: cards-details
title: Les détails des cartes
cites: [rules-card-details]
concepts: [bonus-card]
---

- Les armées **neutres** perdent une troupe chaque saison où leur case ne les
  nourrit pas.
- **Souterrain** : le noble réapparaît libre sur la capitale, sinon sur le plus
  petit château.
- **Embuscade** : le premier de la ligne de succession est capturé.
- **Renfort** : refusé, carte conservée, si la case n'a pas d'armée.
- Ordre de résolution : **Souterrain**, puis **Assassinat**, puis **Justice**.
