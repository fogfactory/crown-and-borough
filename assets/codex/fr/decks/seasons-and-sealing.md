---
kind: deck
id: seasons-and-sealing
title: Saisons et ordres scellés
summary: Le rythme d'une année et comment sceller ses ordres.
journey: first-turn
position: 2
minutes: 4
prerequisites: [goal-and-influence]
concepts: [season, seal]
---
kind: slide
id: four-seasons
title: Quatre saisons par an
cites: [rules-seasons]
concepts: [season]
tracks: [diplomacy]
---

| Saison | Type |
|---|---|
| Printemps, été, automne | **Action** : on déplace et on combat |
| Hiver | **Gestion** : on bâtit, on fonde, on marie, on élit |

Le nombre d'années est fixé à la création de la partie.

---
kind: slide
id: action-season
title: Une saison d'action
cites: [rules-seasons]
concepts: [season, seal]
---

1. Les ordres sont donnés, puis **scellés**.
2. Tout le monde est résolu **en même temps**.
3. Le contrôle des territoires est mis à jour.
4. Revenus et ravitaillement sont calculés sur les **positions finales**.
5. Le **rapport de tour** arrive.

Tu ne vois pas les ordres des autres avant la résolution.

---
kind: slide
id: draft-and-seal
title: Esquisser et sceller
why: "Une seule erreur fait rejeter tous les ordres scellés : scellez assez tôt pour pouvoir rompre le sceau et corriger."
cites: [rules-sealing]
concepts: [seal]
tracks: [diplomacy]
check:
  question: "Toutes les autres maisons ont scellé, pas toi : ton esquisse est enregistrée. Que se passe-t-il ?"
  options:
    - "Le tour attend : il se résout quand toutes les maisons ont scellé."
    - "Le tour est résolu sans toi, avec ton esquisse."
    - "Le tour est résolu sans toi, et tes ordres sont perdus."
  answer: 0
  explain: "Seuls des ordres scellés sont lus. Le tour attend, sauf si l'hôte force la résolution ou si l'échéance arrive : ton esquisse est alors scellée à ta place, avec ses lignes valides."
---

| État | Sens |
|---|---|
| **En attente** | rien d'enregistré |
| **Esquissé** | enregistré, non vérifié |
| **Scellé** | vérifié, lu par la résolution |

**Sceller** vérifie les ordres : une erreur les fait refuser **en entier**.
**Rompre le sceau** les rend modifiables, tant que le tour n'est pas résolu.

---
kind: slide
id: when-time-runs-out
title: Si tu n'as pas scellé à temps
why: "À l'échéance, votre brouillon est scellé avec ses seules lignes valides : une chaîne invalide est écartée entière."
cites: [rules-sealing]
concepts: [seal]
tracks: [diplomacy]
---

Si l'hôte résout avant toi, ou à l'échéance, ton esquisse est **scellée à ta
place**, avec ses **lignes valides** seulement. Une chaîne invalide est écartée
entièrement.

Sans rien de valide, ta maison joue **sans ordres**. Le rapport t'explique ce
qui a été écarté, et tous voient qui n'avait pas scellé.

---
kind: slide
id: public-and-secret
title: Public et secret
cites: [rules-visibility]
concepts: [report]
---

**Public** : la carte, les armées, les stocks, les infrastructures, la
position des nobles.

**Secret** : les **intentions**. Les autres ne voient que le résultat.

À la fin de la partie, la **chronique** révèle les ordres de tous les tours.
