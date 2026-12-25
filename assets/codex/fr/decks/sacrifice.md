---
kind: deck
id: sacrifice
title: Sacrifier des troupes
summary: La mise qu'un noble peut ajouter à une attaque, et ce qu'elle coûte.
journey: support-and-standoffs
position: 4
minutes: 3
prerequisites: [combat-support]
concepts: [sacrifice, strength]
---
kind: slide
id: bet-troops
title: Parier des troupes
why: "Un pari ne paie que s'il fait basculer une égalité ou une défaite de peu ; sinon vous perdez des troupes pour rien."
cites: [rules-sacrifice]
concepts: [sacrifice, strength]
tracks: [diplomacy, fief]
---

Une armée commandée par un **noble libre** peut **parier** `n` de ses troupes, au plus la
taille de l'armée : elles comptent une **seconde fois** dans la force de
l'attaque :

```text
GFO A TPR 2
```

La mise s'ajoute à la force de l'**attaque**, mais **pas** à celle de ses
soutiens.

---
kind: slide
id: bet-loss
title: Ce que coûte la mise
why: "Une attaque ratée, égalité comprise, perd toutes les troupes pariées."
cites: [rules-sacrifice]
concepts: [sacrifice, strength]
tracks: [diplomacy, fief, veteran]
check:
  question: "Ton attaque aurait gagné même sans la mise. Combien de troupes perds-tu ?"
  options:
    - "Aucune."
    - "Toute la mise."
    - "La moitié de la mise."
  answer: 0
  explain: "Si l'attaque l'emporte, on ne perd que les troupes qu'il fallait pour vaincre, au plus la mise : aucune si l'attaque l'aurait emporté sans elle."
---

- Si l'attaque **échoue** (égalité comprise), les `n` troupes sont **perdues**.
- Si elle l'**emporte**, on ne perd que celles qu'il **fallait** pour vaincre :
  aucune si elle aurait gagné sans la mise.
- Une armée réduite à **zéro** disparaît. Son noble est capturé par l'armée
  attaquée si elle tient sa case et porte un noble ; sinon il meurt.

---
kind: slide
id: bet-example
title: Un exemple chiffré
cites: [rules-sacrifice]
concepts: [sacrifice, strength]
tracks: [veteran]
---

Grangefort attaque Terrepierre (défense **4**) avec 2 troupes + 1 noble = **3**.

```text
GFO A TPR 1   # mise de 1
GFO A TPR 2   # mise de 2
```

- Mise **1** : force 4, égalité, l'attaque **échoue** et la troupe est perdue.
- Mise **2** : force 5, elle **l'emporte**, mais perd ses 2 troupes, car il les
  lui fallait : l'armée disparaît.
