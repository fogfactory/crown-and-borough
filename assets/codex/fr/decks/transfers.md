---
kind: deck
id: transfers
title: Les transferts
summary: Envoyer des ressources à un château, un village, un dépôt ou une armée.
journey: feeding-armies
position: 5
minutes: 2
prerequisites: [famine]
concepts: [transfer]
---
kind: slide
id: send-resources
title: Envoyer des vivres
cites: [rules-orders-table, rules-transfers]
concepts: [transfer]
tracks: [diplomacy, fief]
---

```text
ROS T FOU 2
```

Une armée envoie `N` R, pris sur le **stock de sa case**, vers un château ou un
village actif, un dépôt, ou une **armée d'un autre propriétaire**, à
{{supply_range}} cases ou moins de sa grille.

Le transfert est exécuté **après les combats et les manœuvres** ; l'armée ne fait
rien d'autre ce tour-là. Une armée **affamée** ne peut pas transférer.

---
kind: slide
id: transfer-limits
title: Plafond et interception
why: "Une troisième armée sur le chemin prend le convoi : vérifiez la route avant d'envoyer."
cites: [rules-transfers]
concepts: [transfer]
tracks: [veteran]
check:
  question: "Une armée tierce tient une case sur le trajet d'un transfert. Que deviennent les R ?"
  options:
    - "Ils arrivent normalement."
    - "Ils sont posés sur la première case tenue par cette armée."
    - "Ils reviennent à l'émetteur."
  answer: 1
  explain: "Une armée qui n'est ni celle de l'émetteur ni celle du destinataire et qui tient une case du chemin intercepte le convoi : les R sont posés sur la première case ainsi tenue."
---

- Le montant est **plafonné** au coût de ravitaillement d'une armée de cette
  taille.
- **Hors de portée**, l'ordre est invalide.
- Une armée **tierce** qui tient une case du chemin **intercepte** le convoi.
- En **boucle**, un stock insuffisant envoie ce qui reste et termine l'ordre.
