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
image: "/codex/{lang}/four-seasons.svg"
image_alt: Trois saisons d'action puis l'hiver, saison de gestion
---

Printemps, été, automne : on **déplace et on combat**. L'hiver : on **gère**,
sans mouvement ni combat.

Le nombre d'années est fixé à la création de la partie.

---
kind: slide
id: action-season
title: Une saison d'action
cites: [rules-seasons]
concepts: [season, seal]
image: "/codex/{lang}/action-season.svg"
image_alt: Les cinq étapes d'une saison d'action
---

Tout le monde est résolu **en même temps**, sur les **positions finales**.

Tu ne vois pas les ordres des autres avant la résolution, et eux ne voient pas
les tiens.

---
kind: slide
id: draft-and-seal
title: Esquisser et sceller
cites: [rules-sealing]
concepts: [seal]
image: "/codex/{lang}/seal-states.svg"
image_alt: "Trois états des ordres : en attente, esquissé, scellé"
check:
  question: "Tu as enregistré une esquisse mais tu ne l'as pas scellée. Le tour est résolu. Que deviennent tes ordres ?"
  options:
    - "Ils sont écartés : seuls des ordres scellés sont lus."
    - "Ils sont joués normalement."
    - "Ils sont joués à la saison suivante."
  answer: 0
  explain: "Seuls des ordres scellés sont lus par la résolution. Seule exception : si l'hôte déclenche la résolution, ton esquisse est scellée à ta place avec ses lignes valides."
---

- **Esquisser** garde tes ordres, même invalides.
- **Sceller** les vérifie : une erreur les fait refuser **en entier**.
- **Rompre le sceau** les rend modifiables, tant que le tour n'est pas résolu.

---
kind: slide
id: when-time-runs-out
title: Si tu n'as pas scellé à temps
cites: [rules-sealing]
concepts: [seal]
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
